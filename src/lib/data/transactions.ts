import { prisma } from "@/lib/prisma";
import { getOrCreateDefaultHousehold } from "./households";
import { TransactionType } from "@prisma/client";
import { apiClient } from "@/lib/api-client";

export async function getTransactionsPageData(filters?: {
  type?: "ALL" | "EXPENSE" | "INCOME" | "TRANSFER";
  walletId?: string;
  categoryId?: string;
  searchQuery?: string;
}) {
  const household = await getOrCreateDefaultHousehold();
  const householdId = household.id;

  // 1. Wallets & Categories for filter options (Go API primary -> Prisma fallback)
  let wallets: any[] = [];
  let categories: any[] = [];
  try {
    const [wRes, cRes] = await Promise.all([
      apiClient.getWallets(),
      apiClient.getCategories(false),
    ]);
    if (wRes?.wallets) wallets = wRes.wallets;
    if (cRes?.categories) categories = cRes.categories;
  } catch {
    // ignore, will fallback
  }

  if (wallets.length === 0) {
    wallets = await prisma.wallet.findMany({
      where: { householdId, deletedAt: null },
      select: { id: true, name: true, type: true },
    });
  }

  if (categories.length === 0) {
    categories = await prisma.category.findMany({
      where: { householdId, isArchived: false },
      select: { id: true, name: true, kind: true, icon: true },
    });
  }

  // 2. Query conditions
  const whereClause: any = {
    householdId,
    deletedAt: null,
  };

  if (filters?.type && filters.type !== "ALL") {
    whereClause.type = filters.type as TransactionType;
  }

  if (filters?.walletId && filters.walletId !== "ALL") {
    whereClause.OR = [
      { walletId: filters.walletId },
      { toWalletId: filters.walletId },
    ];
  }

  if (filters?.categoryId && filters.categoryId !== "ALL") {
    whereClause.categoryId = filters.categoryId;
  }

  if (filters?.searchQuery && filters.searchQuery.trim() !== "") {
    whereClause.note = {
      contains: filters.searchQuery.trim(),
      mode: "insensitive",
    };
  }

  // 3. Fetch Transactions (Go API Primary -> Prisma Fallback)
  let formattedTransactions: any[] | null = null;
  try {
    const res = await apiClient.getTransactions({
      type: filters?.type !== "ALL" ? filters?.type : undefined,
      walletId: filters?.walletId !== "ALL" ? filters?.walletId : undefined,
      categoryId: filters?.categoryId !== "ALL" ? filters?.categoryId : undefined,
    });

    if (res?.transactions) {
      formattedTransactions = res.transactions.map((tx) => {
        const occurred = new Date(tx.occurredOn);
        return {
          id: tx.id,
          amount: tx.amount,
          type: tx.type,
          note: tx.note || tx.categoryName || "Transaksi",
          categoryName: tx.categoryName || (tx.type === "TRANSFER" ? "Transfer Saldo" : "Umum"),
          categoryIcon: tx.categoryIcon || null,
          walletName: tx.walletName,
          toWalletName: tx.toWalletName || null,
          occurredOn: occurred.toISOString(),
          dateFormatted: occurred.toLocaleDateString("id-ID", {
            weekday: "short",
            day: "numeric",
            month: "short",
            year: "numeric",
          }),
          creatorName: "Keluarga",
        };
      });
    }
  } catch (err: any) {
    console.warn("[Transactions] Go API unavailable, falling back to Prisma:", err?.message);
  }

  if (!formattedTransactions) {
    const rawTransactions = await prisma.transaction.findMany({
      where: whereClause,
      orderBy: { occurredOn: "desc" },
      take: 100,
      include: {
        wallet: { select: { id: true, name: true } },
        toWallet: { select: { id: true, name: true } },
        category: { select: { id: true, name: true, icon: true } },
        createdBy: { select: { displayName: true } },
      },
    });

    formattedTransactions = rawTransactions.map((tx) => {
      const amt = Number(tx.amount);
      return {
        id: tx.id,
        amount: amt,
        type: tx.type,
        note: tx.note || tx.category?.name || "Transaksi",
        categoryName: tx.category?.name || (tx.type === "TRANSFER" ? "Transfer Saldo" : "Umum"),
        categoryIcon: tx.category?.icon || null,
        walletName: tx.wallet.name,
        toWalletName: tx.toWallet?.name || null,
        occurredOn: tx.occurredOn.toISOString(),
        dateFormatted: tx.occurredOn.toLocaleDateString("id-ID", {
          weekday: "short",
          day: "numeric",
          month: "short",
          year: "numeric",
        }),
        creatorName: tx.createdBy.displayName,
      };
    });
  }

  // 4. Calculate totals
  let totalExpense = 0;
  let totalIncome = 0;
  for (const tx of formattedTransactions) {
    if (tx.type === "EXPENSE") totalExpense += tx.amount;
    if (tx.type === "INCOME") totalIncome += tx.amount;
  }

  return {
    householdName: household.name,
    wallets,
    categories,
    transactions: formattedTransactions,
    totalExpense,
    totalIncome,
    netFlow: totalIncome - totalExpense,
    count: formattedTransactions.length,
  };
}


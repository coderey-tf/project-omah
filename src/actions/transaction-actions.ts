"use server";

import { prisma } from "@/lib/prisma";
import { CreateTransactionSchema } from "@/types/schemas";
import { revalidatePath } from "next/cache";
import { checkAndSendBudgetWarning } from "@/lib/data/budgets";
import { apiClient } from "@/lib/api-client";

export async function createTransactionAction(input: unknown) {
  try {
    const parsed = CreateTransactionSchema.parse(input);

    try {
      // 1. Primary: Use Go Backend API
      await apiClient.createTransaction({
        type: parsed.type,
        amount: parsed.amount,
        categoryId: parsed.type !== "TRANSFER" ? parsed.categoryId : null,
        walletId: parsed.walletId,
        toWalletId: parsed.type === "TRANSFER" ? parsed.toWalletId : null,
        occurredOn: parsed.occurredOn instanceof Date 
          ? parsed.occurredOn.toISOString().split("T")[0] 
          : String(parsed.occurredOn),
        note: parsed.description || undefined,
      });

      revalidatePath("/");
      revalidatePath("/transactions");
      revalidatePath("/settings");

      return { success: true };
    } catch (apiErr: any) {
      console.warn("Go API error, falling back to Prisma for createTransaction:", apiErr?.message);
    }

    // 2. Fallback: Prisma direct execution
    const wallet = await prisma.wallet.findUnique({
      where: { id: parsed.walletId },
    });
    if (!wallet) throw new Error("Dompet tidak ditemukan");

    const profile = await prisma.profile.findFirst({
      where: { householdId: wallet.householdId },
    });
    if (!profile) throw new Error("Profil pengguna tidak ditemukan");

    await prisma.transaction.create({
      data: {
        householdId: wallet.householdId,
        walletId: parsed.walletId,
        toWalletId: parsed.type === "TRANSFER" ? parsed.toWalletId : null,
        categoryId: parsed.type !== "TRANSFER" ? parsed.categoryId : null,
        amount: BigInt(parsed.amount),
        type: parsed.type,
        note: parsed.description || null,
        createdById: profile.id,
        occurredOn: new Date(parsed.occurredOn),
      },
    });

    if (parsed.type === "EXPENSE" && parsed.categoryId) {
      checkAndSendBudgetWarning(wallet.householdId, parsed.categoryId).catch((e) =>
        console.error("Budget check warning failed:", e)
      );
    }

    revalidatePath("/");
    revalidatePath("/transactions");
    revalidatePath("/settings");
    return { success: true };
  } catch (error: any) {
    return { success: false, error: error.message || "Gagal mencatat transaksi" };
  }
}



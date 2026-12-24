/**
 * API Client for Go Backend (OmahKu API)
 * Supports both Server Components (RSC) and Client Components with automatic auth forwarding.
 */

const PUBLIC_API_URL = (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080").replace(/\/+$/, "");

function getApiBaseUrl(): string {
  const rawBase =
    typeof window === "undefined"
      ? (process.env.API_INTERNAL_URL || PUBLIC_API_URL).replace(/\/+$/, "")
      : PUBLIC_API_URL;
  return rawBase.endsWith("/api") ? rawBase.slice(0, -4) : rawBase;
}

interface FetchOptions extends RequestInit {
  params?: Record<string, string | number | boolean | undefined | null>;
}

export async function fetchApi<T = any>(endpoint: string, options: FetchOptions = {}): Promise<T> {
  const normalizedEndpoint = endpoint.startsWith("/") ? endpoint : `/${endpoint}`;
  let url = `${getApiBaseUrl()}${normalizedEndpoint}`;

  if (options.params) {
    const searchParams = new URLSearchParams();
    for (const [key, val] of Object.entries(options.params)) {
      if (val !== undefined && val !== null) {
        searchParams.append(key, String(val));
      }
    }
    const queryString = searchParams.toString();
    if (queryString) {
      url += (url.includes("?") ? "&" : "?") + queryString;
    }
  }

  const headers = new Headers(options.headers || {});
  if (!headers.has("Content-Type") && !(options.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }

  // If running on the server (RSC / Server Actions), forward auth cookies & Supabase JWT
  if (typeof window === "undefined") {
    try {
      const { cookies } = await import("next/headers");
      const cookieStore = await cookies();
      const allCookies = cookieStore.toString();
      if (allCookies && !headers.has("Cookie")) {
        headers.set("Cookie", allCookies);
      }

      // Check if logged in via Supabase Auth
      try {
        const { createClient } = await import("@/lib/supabase/server");
        const supabase = await createClient();
        const {
          data: { session },
        } = await supabase.auth.getSession();
        if (session?.access_token && !headers.has("Authorization")) {
          headers.set("Authorization", `Bearer ${session.access_token}`);
        }
      } catch {
        // Ignore supabase session lookup error
      }
    } catch {
      // Outside Next.js request context (e.g. background script)
    }
  }

  const response = await fetch(url, {
    ...options,
    headers,
    credentials: "include",
    cache: options.cache || "no-store",
  });

  if (!response.ok) {
    let errorMsg = `API request failed with status ${response.status}`;
    try {
      const errJson = await response.json();
      errorMsg = errJson.error || errJson.message || errorMsg;
    } catch {
      // Non-JSON error
    }
    throw new Error(errorMsg);
  }

  return response.json();
}

// ── Domain API Methods ────────────────────────────────────────────────────────

export const apiClient = {
  // ── Dashboard ──────────────────────────────────────────────────────────────
  getDashboardSummary: () => fetchApi<{
    totalBalance: number;
    monthIncome: number;
    monthExpense: number;
    netCashflow: number;
    recentTransactions: Array<{
      id: string;
      type: string;
      amount: number;
      categoryName: string;
      walletName: string;
      occurredOn: string;
      note: string;
    }>;
  }>("/api/dashboard/summary"),

  // ── Wallets ────────────────────────────────────────────────────────────────
  getWallets: () =>
    fetchApi<{
      wallets: Array<{
        id: string;
        name: string;
        type: string;
        openingBalance: number;
        balance: number;
      }>;
    }>("/api/wallets"),

  createWallet: (data: { name: string; type: string; openingBalance: number }) =>
    fetchApi("/api/wallets", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  deleteWallet: (id: string) =>
    fetchApi(`/api/wallets/${id}`, {
      method: "DELETE",
    }),

  // ── Categories ─────────────────────────────────────────────────────────────
  getCategories: (includeArchived = false) =>
    fetchApi<{
      categories: Array<{
        id: string;
        name: string;
        kind: "EXPENSE" | "INCOME";
        icon: string;
        isArchived: boolean;
      }>;
    }>("/api/categories", {
      params: { includeArchived },
    }),

  createCategory: (data: { name: string; kind: "EXPENSE" | "INCOME"; icon?: string }) =>
    fetchApi("/api/categories", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  archiveCategory: (id: string, isArchived: boolean) =>
    fetchApi(`/api/categories/${id}/archive`, {
      method: "PATCH",
      body: JSON.stringify({ isArchived }),
    }),

  deleteCategory: (id: string) =>
    fetchApi(`/api/categories/${id}`, {
      method: "DELETE",
    }),

  // ── Transactions ───────────────────────────────────────────────────────────
  getTransactions: (filters?: {
    type?: string;
    walletId?: string;
    categoryId?: string;
    startDate?: string;
    endDate?: string;
  }) =>
    fetchApi<{
      transactions: Array<{
        id: string;
        type: "EXPENSE" | "INCOME" | "TRANSFER";
        amount: number;
        categoryId?: string;
        categoryName?: string;
        categoryIcon?: string;
        walletId: string;
        walletName: string;
        toWalletId?: string;
        toWalletName?: string;
        occurredOn: string;
        note: string;
        createdAt: string;
      }>;
    }>("/api/transactions", {
      params: filters,
    }),

  createTransaction: (data: {
    type: "EXPENSE" | "INCOME" | "TRANSFER";
    amount: number;
    categoryId?: string | null;
    walletId: string;
    toWalletId?: string | null;
    occurredOn: string;
    note?: string;
  }) =>
    fetchApi("/api/transactions", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  deleteTransaction: (id: string) =>
    fetchApi(`/api/transactions/${id}`, {
      method: "DELETE",
    }),

  // ── Budgets ────────────────────────────────────────────────────────────────
  getBudgets: () =>
    fetchApi<{
      budgets: Array<{
        id: string;
        categoryId: string;
        categoryName: string;
        categoryIcon: string;
        limitAmount: number;
        spentAmount: number;
      }>;
    }>("/api/budgets"),

  upsertBudget: (data: { categoryId: string; limitAmount: number; effectiveFrom?: string }) =>
    fetchApi("/api/budgets", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  // ── Recurring Bills ────────────────────────────────────────────────────────
  getBills: () =>
    fetchApi<{
      bills: Array<{
        id: string;
        name: string;
        amount: number;
        period: "MONTHLY" | "YEARLY";
        dueDay: number;
        dueMonth?: number | null;
        lastPaidDueDate?: string | null;
        categoryId?: string | null;
        categoryName?: string;
      }>;
    }>("/api/bills"),

  createBill: (data: {
    name: string;
    amount: number;
    period?: "MONTHLY" | "YEARLY";
    dueDay: number;
    dueMonth?: number | null;
    remindDaysBefore?: number[];
    categoryId?: string | null;
  }) =>
    fetchApi("/api/bills", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  markBillPaid: (id: string) =>
    fetchApi(`/api/bills/${id}/pay`, {
      method: "PATCH",
    }),

  deleteBill: (id: string) =>
    fetchApi(`/api/bills/${id}`, {
      method: "DELETE",
    }),

  // ── Savings Goals ──────────────────────────────────────────────────────────
  getSavingsGoals: () =>
    fetchApi<{
      savingsGoals: Array<{
        id: string;
        name: string;
        targetAmount: number;
        savedAmount: number;
        deadline?: string | null;
      }>;
    }>("/api/savings"),

  createSavingsGoal: (data: {
    name: string;
    targetAmount: number;
    savedAmount?: number;
    deadline?: string | null;
  }) =>
    fetchApi("/api/savings", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  depositSavings: (id: string, amount: number) =>
    fetchApi(`/api/savings/${id}/deposit`, {
      method: "PATCH",
      body: JSON.stringify({ amount }),
    }),

  deleteSavingsGoal: (id: string) =>
    fetchApi(`/api/savings/${id}`, {
      method: "DELETE",
    }),

  // ── Shopping Items ─────────────────────────────────────────────────────────
  getShoppingItems: () =>
    fetchApi<{
      items: Array<{
        id: string;
        name: string;
        quantity: string;
        unit: string;
        estimatedPrice: number;
        isChecked: boolean;
        checkedById?: string | null;
        checkedByName?: string;
      }>;
    }>("/api/shopping"),

  createShoppingItem: (data: {
    name: string;
    quantity?: string;
    unit?: string;
    estimatedPrice?: number;
  }) =>
    fetchApi("/api/shopping", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  toggleShoppingItem: (id: string, isChecked: boolean) =>
    fetchApi(`/api/shopping/${id}/toggle`, {
      method: "PATCH",
      body: JSON.stringify({ isChecked }),
    }),

  deleteShoppingItem: (id: string) =>
    fetchApi(`/api/shopping/${id}`, {
      method: "DELETE",
    }),

  clearCheckedShoppingItems: () =>
    fetchApi("/api/shopping/clear-checked", {
      method: "POST",
    }),

  // ── Tasks ──────────────────────────────────────────────────────────────────
  getTasks: () =>
    fetchApi<{
      tasks: Array<{
        id: string;
        title: string;
        recurrence: string;
        dueDate?: string | null;
        isCompleted: boolean;
        assigneeId?: string | null;
        assigneeName?: string;
      }>;
    }>("/api/tasks"),

  createTask: (data: {
    title: string;
    recurrence?: string;
    dueDate?: string | null;
    assigneeId?: string | null;
  }) =>
    fetchApi("/api/tasks", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  toggleTask: (id: string, isCompleted: boolean) =>
    fetchApi(`/api/tasks/${id}/toggle`, {
      method: "PATCH",
      body: JSON.stringify({ isCompleted }),
    }),

  deleteTask: (id: string) =>
    fetchApi(`/api/tasks/${id}`, {
      method: "DELETE",
    }),

  // ── Reminders ──────────────────────────────────────────────────────────────
  getReminders: () =>
    fetchApi<{
      reminders: Array<{
        id: string;
        title: string;
        eventDate: string;
        recurrence: string;
        remindDaysBefore: number[];
      }>;
    }>("/api/reminders"),

  createReminder: (data: {
    title: string;
    eventDate: string;
    recurrence?: string;
    remindDaysBefore?: number[];
  }) =>
    fetchApi("/api/reminders", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  deleteReminder: (id: string) =>
    fetchApi(`/api/reminders/${id}`, {
      method: "DELETE",
    }),

  // ── Assets & Service Logs ──────────────────────────────────────────────────
  getAssets: () =>
    fetchApi<{
      assets: Array<{
        id: string;
        name: string;
        type: string;
        brandModel?: string | null;
        purchaseDate?: string | null;
        purchasePrice?: number | null;
        serialNumber?: string | null;
        warrantyExpiry?: string | null;
        licensePlate?: string | null;
        currentMileage?: number | null;
        note?: string | null;
      }>;
    }>("/api/assets"),

  createAsset: (data: any) =>
    fetchApi("/api/assets", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  getAssetServices: (assetId: string) =>
    fetchApi<{
      serviceLogs: Array<{
        id: string;
        serviceDate: string;
        mileage?: number | null;
        serviceCenter?: string | null;
        description: string;
        cost: number;
        nextDueDate?: string | null;
        nextMileage?: number | null;
      }>;
    }>(`/api/assets/${assetId}/services`),

  createAssetService: (assetId: string, data: any) =>
    fetchApi(`/api/assets/${assetId}/services`, {
      method: "POST",
      body: JSON.stringify(data),
    }),

  deleteAsset: (id: string) =>
    fetchApi(`/api/assets/${id}`, {
      method: "DELETE",
    }),

  // ── Kondangan ──────────────────────────────────────────────────────────────
  getKondanganRecords: (params?: { type?: string; search?: string }) =>
    fetchApi<{
      records: Array<{
        id: string;
        type: "RECEIVED" | "GIVEN";
        personName: string;
        eventName: string;
        eventDate: string;
        amount?: number | null;
        giftItem?: string | null;
        notes?: string | null;
        transactionId?: string | null;
        createdAt: string;
      }>;
      totalReceived: number;
      totalGiven: number;
    }>("/api/kondangan", { params }),

  createKondangan: (data: {
    type: "RECEIVED" | "GIVEN";
    personName: string;
    eventName: string;
    eventDate: string;
    amount?: number | null;
    giftItem?: string | null;
    notes?: string | null;
    createTransaction?: boolean;
    walletId?: string | null;
  }) =>
    fetchApi("/api/kondangan", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  previewKondangan: (rows: any[]) =>
    fetchApi("/api/kondangan/preview", {
      method: "POST",
      body: JSON.stringify({ rows }),
    }),

  importKondangan: (rows: any[]) =>
    fetchApi("/api/kondangan/import", {
      method: "POST",
      body: JSON.stringify({ rows }),
    }),

  deleteKondangan: (id: string) =>
    fetchApi(`/api/kondangan/${id}`, {
      method: "DELETE",
    }),

  // ── Document Vault ─────────────────────────────────────────────────────────
  getDocuments: (category?: string) =>
    fetchApi<{
      documents: Array<{
        id: string;
        title: string;
        category: string;
        filePath: string;
        fileSize: number;
        mimeType: string;
        description?: string | null;
        expiryDate?: string | null;
        reminderId?: string | null;
        createdById: string;
        uploaderName: string;
        createdAt: string;
      }>;
    }>("/api/vault", { params: { category } }),

  createDocument: (data: any) =>
    fetchApi("/api/vault", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  deleteDocument: (id: string) =>
    fetchApi(`/api/vault/${id}`, {
      method: "DELETE",
    }),

  // ── Meal Plans ─────────────────────────────────────────────────────────────
  getMealPlans: (startDate?: string, endDate?: string) =>
    fetchApi<{
      meals: Array<{
        id: string;
        planDate: string;
        slot: string;
        dishName: string;
        recipeUrl?: string | null;
        notes?: string | null;
        isCooked: boolean;
      }>;
    }>("/api/meals", { params: { startDate, endDate } }),

  upsertMealPlan: (data: {
    planDate: string;
    slot: string;
    dishName: string;
    recipeUrl?: string | null;
    notes?: string | null;
  }) =>
    fetchApi("/api/meals", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  toggleMealCooked: (id: string, isCooked: boolean) =>
    fetchApi(`/api/meals/${id}/cooked`, {
      method: "PATCH",
      body: JSON.stringify({ isCooked }),
    }),

  deleteMealPlan: (id: string) =>
    fetchApi(`/api/meals/${id}`, {
      method: "DELETE",
    }),
};

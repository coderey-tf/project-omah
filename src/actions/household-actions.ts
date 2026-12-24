"use server";

import { prisma } from "@/lib/prisma";
import { getOrCreateDefaultHousehold } from "@/lib/data/households";
import { revalidatePath } from "next/cache";

export async function updatePeriodStartDayAction(periodStartDay: number) {
  try {
    const day = Math.floor(Number(periodStartDay));
    if (!Number.isFinite(day) || day < 1 || day > 28) {
      return {
        success: false,
        error: "Tanggal awal periode harus antara 1 sampai 28",
      };
    }

    const household = await getOrCreateDefaultHousehold();

    await prisma.household.update({
      where: { id: household.id },
      data: { periodStartDay: day },
    });

    revalidatePath("/");
    revalidatePath("/settings");
    revalidatePath("/budgets");
    return { success: true, periodStartDay: day };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal menyimpan tanggal awal periode",
    };
  }
}

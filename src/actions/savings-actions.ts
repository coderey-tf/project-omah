"use server";

import { CreateSavingsGoalSchema, UpdateSavingsAmountSchema } from "@/types/schemas";
import {
  createSavingsGoal,
  updateSavedAmount,
  deleteSavingsGoal,
} from "@/lib/data/savings";
import { getOrCreateDefaultHousehold } from "@/lib/data/households";
import { revalidatePath } from "next/cache";
import { apiClient, fetchApi } from "@/lib/api-client";

export async function createSavingsGoalAction(input: unknown) {
  try {
    const parsed = CreateSavingsGoalSchema.parse(input);

    try {
      // 1. Primary: Go Backend API
      await apiClient.createSavingsGoal({
        name: parsed.name,
        targetAmount: parsed.targetAmount,
        savedAmount: parsed.savedAmount,
        deadline: parsed.deadline
          ? parsed.deadline instanceof Date
            ? parsed.deadline.toISOString().split("T")[0]
            : String(parsed.deadline)
          : null,
      });

      revalidatePath("/");
      revalidatePath("/settings");

      return {
        success: true,
        message: "Target tabungan berhasil ditambahkan",
      };
    } catch (apiErr: any) {
      console.warn("Go API error, falling back to Prisma for createSavingsGoal:", apiErr?.message);
    }

    // 2. Fallback: Prisma direct execution
    const household = await getOrCreateDefaultHousehold();
    const result = await createSavingsGoal(household.id, {
      name: parsed.name,
      targetAmount: parsed.targetAmount,
      savedAmount: parsed.savedAmount,
      deadline: parsed.deadline || null,
    });

    revalidatePath("/");
    revalidatePath("/settings");

    return {
      success: true,
      message: "Target tabungan berhasil ditambahkan",
      data: result,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal membuat target tabungan",
    };
  }
}

export async function updateSavedAmountAction(input: unknown) {
  try {
    const parsed = UpdateSavingsAmountSchema.parse(input);

    try {
      // 1. Primary: Go Backend API
      await fetchApi(`/api/savings/${parsed.goalId}/deposit`, {
        method: "PATCH",
        body: JSON.stringify({ savedAmount: parsed.savedAmount }),
      });

      revalidatePath("/");
      revalidatePath("/settings");

      return {
        success: true,
        message: "Saldo tabungan berhasil diperbarui",
      };
    } catch (apiErr: any) {
      console.warn("Go API error, falling back to Prisma for updateSavedAmount:", apiErr?.message);
    }

    // 2. Fallback: Prisma direct execution
    const household = await getOrCreateDefaultHousehold();
    const result = await updateSavedAmount(
      parsed.goalId,
      household.id,
      parsed.savedAmount
    );

    revalidatePath("/");
    revalidatePath("/settings");

    return {
      success: true,
      message: "Saldo tabungan berhasil diperbarui",
      data: result,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal memperbarui saldo tabungan",
    };
  }
}

export async function deleteSavingsGoalAction(goalId: string) {
  try {
    try {
      // 1. Primary: Go Backend API
      await apiClient.deleteSavingsGoal(goalId);

      revalidatePath("/");
      revalidatePath("/settings");

      return {
        success: true,
        message: "Target tabungan berhasil dihapus",
      };
    } catch (apiErr: any) {
      console.warn("Go API error, falling back to Prisma for deleteSavingsGoal:", apiErr?.message);
    }

    // 2. Fallback: Prisma direct execution
    const household = await getOrCreateDefaultHousehold();
    await deleteSavingsGoal(goalId, household.id);

    revalidatePath("/");
    revalidatePath("/settings");

    return {
      success: true,
      message: "Target tabungan berhasil dihapus",
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal menghapus target tabungan",
    };
  }
}

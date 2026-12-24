import { prisma } from "@/lib/prisma";
import { getOrCreateDefaultHousehold } from "./households";
import { apiClient } from "@/lib/api-client";

export async function getShoppingPageData() {
  const household = await getOrCreateDefaultHousehold();
  const householdId = household.id;

  // 1. Primary: Go Backend API
  try {
    const res = await apiClient.getShoppingItems();
    if (res?.items) {
      const items = res.items.map((item) => ({
        id: item.id,
        name: item.name,
        quantity: item.quantity || "1",
        checked: item.isChecked,
        checkedAt: null,
      }));

      const checkedCount = items.filter((i) => i.checked).length;
      const totalCount = items.length;
      const progressPercent = totalCount > 0 ? Math.round((checkedCount / totalCount) * 100) : 0;

      return {
        householdName: household.name,
        listId: "default-list",
        listName: "Kebutuhan Dapur & Mingguan",
        items,
        checkedCount,
        totalCount,
        progressPercent,
      };
    }
  } catch {
    // fallback to Prisma
  }

  // 2. Fallback: Prisma direct execution
  let shoppingList = await prisma.shoppingList.findFirst({
    where: { householdId, isArchived: false },
    include: {
      items: {
        orderBy: [{ checked: "asc" }, { sortOrder: "asc" }, { createdAt: "desc" }],
      },
    },
  });

  if (!shoppingList) {
    shoppingList = await prisma.shoppingList.create({
      data: {
        householdId,
        name: "Kebutuhan Dapur & Mingguan",
      },
      include: {
        items: true,
      },
    });
  }

  const items = shoppingList.items.map((item) => ({
    id: item.id,
    name: item.name,
    quantity: item.quantity || "1",
    checked: item.checked,
    checkedAt: item.checkedAt?.toISOString() || null,
  }));

  const checkedCount = items.filter((i) => i.checked).length;
  const totalCount = items.length;
  const progressPercent = totalCount > 0 ? Math.round((checkedCount / totalCount) * 100) : 0;

  return {
    householdName: household.name,
    listId: shoppingList.id,
    listName: shoppingList.name,
    items,
    checkedCount,
    totalCount,
    progressPercent,
  };
}

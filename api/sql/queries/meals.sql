-- name: ListMealPlansByHousehold :many
SELECT id, household_id, plan_date, slot, dish_name, recipe_url, ingredients, notes, is_cooked, created_at, updated_at
FROM meal_plans
WHERE household_id = $1 AND plan_date >= $2 AND plan_date <= $3
ORDER BY plan_date ASC, slot ASC;

-- name: UpsertMealPlan :one
INSERT INTO meal_plans (
    household_id, plan_date, slot, dish_name, recipe_url, ingredients, notes, is_cooked, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (household_id, plan_date, slot)
DO UPDATE SET 
    dish_name = EXCLUDED.dish_name,
    recipe_url = EXCLUDED.recipe_url,
    ingredients = EXCLUDED.ingredients,
    notes = EXCLUDED.notes,
    updated_at = CURRENT_TIMESTAMP
RETURNING id, household_id, plan_date, slot, dish_name, recipe_url, ingredients, notes, is_cooked, created_at, updated_at;

-- name: ToggleMealCooked :one
UPDATE meal_plans
SET is_cooked = $4, updated_at = CURRENT_TIMESTAMP
WHERE household_id = $1 AND plan_date = $2 AND slot = $3
RETURNING id, household_id, plan_date, slot, dish_name, recipe_url, ingredients, notes, is_cooked, created_at, updated_at;

-- name: DeleteMealPlan :exec
DELETE FROM meal_plans
WHERE id = $1 AND household_id = $2;

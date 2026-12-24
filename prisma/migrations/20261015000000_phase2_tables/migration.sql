-- =============================================================================
-- FASE 2: Brankas Dokumen, Aset & Servis, Kondangan, Meal Planner
-- =============================================================================

-- CreateEnum
CREATE TYPE "DocumentCategory" AS ENUM ('IDENTITY', 'PROPERTY', 'VEHICLE', 'INSURANCE', 'WARRANTY', 'OTHER');

-- CreateEnum
CREATE TYPE "AssetType" AS ENUM ('VEHICLE_CAR', 'VEHICLE_MOTORCYCLE', 'ELECTRONIC', 'HOME_APPLIANCE', 'JEWELRY_VALUABLE', 'OTHER');

-- CreateEnum
CREATE TYPE "KondanganType" AS ENUM ('RECEIVED', 'GIVEN');

-- CreateEnum
CREATE TYPE "MealSlot" AS ENUM ('BREAKFAST', 'LUNCH', 'DINNER', 'SNACK');

-- CreateTable
CREATE TABLE "document_vaults" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "household_id" UUID NOT NULL,
    "title" TEXT NOT NULL,
    "category" "DocumentCategory" NOT NULL DEFAULT 'OTHER',
    "file_path" TEXT NOT NULL,
    "file_size" INTEGER NOT NULL,
    "mime_type" TEXT NOT NULL,
    "description" TEXT,
    "expiry_date" DATE,
    "reminder_id" UUID,
    "created_by_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL,
    "deleted_at" TIMESTAMPTZ(3),

    CONSTRAINT "document_vaults_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "assets" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "household_id" UUID NOT NULL,
    "name" TEXT NOT NULL,
    "type" "AssetType" NOT NULL DEFAULT 'OTHER',
    "brand_model" TEXT,
    "purchase_date" DATE,
    "purchase_price" BIGINT,
    "serial_number" TEXT,
    "warranty_expiry" DATE,
    "license_plate" TEXT,
    "current_mileage" INTEGER,
    "note" TEXT,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL,
    "deleted_at" TIMESTAMPTZ(3),

    CONSTRAINT "assets_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "asset_service_logs" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "asset_id" UUID NOT NULL,
    "household_id" UUID NOT NULL,
    "service_date" DATE NOT NULL,
    "mileage" INTEGER,
    "service_center" TEXT,
    "description" TEXT NOT NULL,
    "cost" BIGINT NOT NULL DEFAULT 0,
    "transaction_id" UUID,
    "next_due_date" DATE,
    "next_mileage" INTEGER,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL,

    CONSTRAINT "asset_service_logs_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "kondangan_records" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "household_id" UUID NOT NULL,
    "type" "KondanganType" NOT NULL,
    "person_name" TEXT NOT NULL,
    "event_name" TEXT NOT NULL,
    "event_date" DATE NOT NULL,
    "amount" BIGINT,
    "gift_item" TEXT,
    "notes" TEXT,
    "transaction_id" UUID,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL,
    "deleted_at" TIMESTAMPTZ(3),

    CONSTRAINT "kondangan_records_pkey" PRIMARY KEY ("id")
);

-- CreateTable
CREATE TABLE "meal_plans" (
    "id" UUID NOT NULL DEFAULT gen_random_uuid(),
    "household_id" UUID NOT NULL,
    "plan_date" DATE NOT NULL,
    "slot" "MealSlot" NOT NULL DEFAULT 'DINNER',
    "dish_name" TEXT NOT NULL,
    "recipe_url" TEXT,
    "ingredients" JSONB,
    "notes" TEXT,
    "is_cooked" BOOLEAN NOT NULL DEFAULT false,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL,

    CONSTRAINT "meal_plans_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE UNIQUE INDEX "document_vaults_reminder_id_key" ON "document_vaults"("reminder_id");
CREATE INDEX "document_vaults_household_id_category_idx" ON "document_vaults"("household_id", "category");

CREATE INDEX "assets_household_id_type_idx" ON "assets"("household_id", "type");

CREATE UNIQUE INDEX "asset_service_logs_transaction_id_key" ON "asset_service_logs"("transaction_id");
CREATE INDEX "asset_service_logs_asset_id_service_date_idx" ON "asset_service_logs"("asset_id", "service_date" DESC);
CREATE INDEX "asset_service_logs_household_id_idx" ON "asset_service_logs"("household_id");

CREATE UNIQUE INDEX "kondangan_records_transaction_id_key" ON "kondangan_records"("transaction_id");
CREATE INDEX "kondangan_records_household_id_person_name_idx" ON "kondangan_records"("household_id", "person_name");
CREATE INDEX "kondangan_records_household_id_event_date_idx" ON "kondangan_records"("household_id", "event_date" DESC);

CREATE UNIQUE INDEX "meal_plans_household_id_plan_date_slot_key" ON "meal_plans"("household_id", "plan_date", "slot");
CREATE INDEX "meal_plans_household_id_plan_date_idx" ON "meal_plans"("household_id", "plan_date");

-- AddForeignKey
ALTER TABLE "document_vaults" ADD CONSTRAINT "document_vaults_household_id_fkey" FOREIGN KEY ("household_id") REFERENCES "households"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "document_vaults" ADD CONSTRAINT "document_vaults_created_by_id_fkey" FOREIGN KEY ("created_by_id") REFERENCES "profiles"("id") ON DELETE NO ACTION ON UPDATE CASCADE;
ALTER TABLE "document_vaults" ADD CONSTRAINT "document_vaults_reminder_id_fkey" FOREIGN KEY ("reminder_id") REFERENCES "reminders"("id") ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "assets" ADD CONSTRAINT "assets_household_id_fkey" FOREIGN KEY ("household_id") REFERENCES "households"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "asset_service_logs" ADD CONSTRAINT "asset_service_logs_asset_id_fkey" FOREIGN KEY ("asset_id") REFERENCES "assets"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "asset_service_logs" ADD CONSTRAINT "asset_service_logs_household_id_fkey" FOREIGN KEY ("household_id") REFERENCES "households"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "asset_service_logs" ADD CONSTRAINT "asset_service_logs_transaction_id_fkey" FOREIGN KEY ("transaction_id") REFERENCES "transactions"("id") ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "kondangan_records" ADD CONSTRAINT "kondangan_records_household_id_fkey" FOREIGN KEY ("household_id") REFERENCES "households"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "kondangan_records" ADD CONSTRAINT "kondangan_records_transaction_id_fkey" FOREIGN KEY ("transaction_id") REFERENCES "transactions"("id") ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "meal_plans" ADD CONSTRAINT "meal_plans_household_id_fkey" FOREIGN KEY ("household_id") REFERENCES "households"("id") ON DELETE CASCADE ON UPDATE CASCADE;

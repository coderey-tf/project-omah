-- Add local email/password authentication columns to profiles
ALTER TABLE "profiles"
  ADD COLUMN IF NOT EXISTS "email" TEXT,
  ADD COLUMN IF NOT EXISTS "password_hash" TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS "profiles_email_key" ON "profiles"("email");

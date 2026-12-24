"use server";

import { prisma } from "@/lib/prisma";
import crypto from "crypto";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { cookies } from "next/headers";
import { CategoryKind, MemberRole } from "@prisma/client";
import { createClient } from "@/lib/supabase/server";
import { signSessionCookie } from "@/lib/session";

function isSupabaseConfigured(): boolean {
  const url = process.env.NEXT_PUBLIC_SUPABASE_URL;
  const key = process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY;
  return Boolean(
    url &&
      key &&
      key !== "placeholder-anon-key" &&
      key !== "your-supabase-anon-key" &&
      !url.includes("[PROJECT_REF]") &&
      !url.includes("placeholder")
  );
}

function hashToken(token: string): string {
  return crypto.createHash("sha256").update(token).digest("hex");
}

function hashPassword(password: string): string {
  const salt = crypto.randomBytes(16).toString("hex");
  const derived = crypto.scryptSync(password, salt, 64).toString("hex");
  return `${salt}:${derived}`;
}

function verifyPassword(password: string, stored: string): boolean {
  const parts = stored.split(":");
  if (parts.length !== 2) return false;
  const [salt, keyHex] = parts;
  const derived = crypto.scryptSync(password, salt, 64);
  const keyBuf = Buffer.from(keyHex, "hex");
  if (derived.length !== keyBuf.length) return false;
  return crypto.timingSafeEqual(derived, keyBuf);
}

async function setSessionCookie(profile: {
  id: string;
  displayName: string;
  role: MemberRole;
  householdId: string;
  email: string;
}) {
  const cookieStore = await cookies();
  cookieStore.set(
    "omah_session",
    signSessionCookie({
      id: profile.id,
      displayName: profile.displayName,
      role: profile.role,
      householdId: profile.householdId,
      email: profile.email,
    }),
    {
      httpOnly: true,
      secure: process.env.NODE_ENV === "production",
      maxAge: 60 * 60 * 24 * 30, // 30 days
      path: "/",
      sameSite: "lax",
    }
  );
}

export async function createInvitationAction(householdId: string) {
  try {
    // 1. Verify current member count
    const memberCount = await prisma.profile.count({
      where: { householdId },
    });

    if (memberCount >= 2) {
      return {
        success: false,
        error: "Rumah tangga sudah mencapai batas maksimal 2 anggota (Suami & Istri)",
      };
    }

    // 2. Find admin profile
    const adminProfile = await prisma.profile.findFirst({
      where: { householdId, role: MemberRole.ADMIN },
    });
    if (!adminProfile) throw new Error("Profil admin tidak ditemukan");

    // 3. Generate raw token and hash
    const rawToken = crypto.randomBytes(24).toString("hex");
    const tokenHash = hashToken(rawToken);

    // 4. Save to database
    await prisma.invitation.create({
      data: {
        householdId,
        tokenHash,
        createdById: adminProfile.id,
        expiresAt: new Date(Date.now() + 7 * 86400000), // 7 days validity
      },
    });

    revalidatePath("/settings");
    return {
      success: true,
      rawToken,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal membuat tautan undangan",
    };
  }
}

export async function acceptInvitationAction(rawToken: string, displayName: string) {
  try {
    if (!displayName.trim()) {
      return { success: false, error: "Nama panggilan wajib diisi" };
    }

    const tokenHash = hashToken(rawToken);

    // 1. Find invitation
    const invitation = await prisma.invitation.findUnique({
      where: { tokenHash },
      include: { household: true },
    });

    if (!invitation) {
      return { success: false, error: "Tautan undangan tidak valid atau tidak ditemukan" };
    }

    // Reject invitations that have already been used (prevent replay login)
    if (invitation.usedAt) {
      return {
        success: false,
        error: "Tautan undangan ini sudah pernah digunakan. Silakan masuk melalui halaman login.",
      };
    }

    if (new Date() > invitation.expiresAt) {
      return { success: false, error: "Tautan undangan telah kedaluwarsa" };
    }

    // 2. Enforce 2 members max
    const memberCount = await prisma.profile.count({
      where: { householdId: invitation.householdId },
    });

    if (memberCount >= 2) {
      return {
        success: false,
        error: "Rumah tangga sudah mencapai batas maksimal 2 anggota",
      };
    }

    // 3. Create partner profile
    const newProfile = await prisma.profile.create({
      data: {
        id: crypto.randomUUID(),
        householdId: invitation.householdId,
        displayName: displayName.trim(),
        role: MemberRole.MEMBER,
      },
    });

    // 4. Mark invitation as used
    await prisma.invitation.update({
      where: { id: invitation.id },
      data: {
        usedAt: new Date(),
        usedById: newProfile.id,
      },
    });

    // 5. Automatically create signed session cookie for the new member
    await setSessionCookie({
      id: newProfile.id,
      displayName: newProfile.displayName,
      role: MemberRole.MEMBER,
      householdId: invitation.householdId,
      email: `${newProfile.displayName.toLowerCase().replace(/\s+/g, "")}@omah.local`,
    });

    revalidatePath("/");
    revalidatePath("/settings");
    return {
      success: true,
      householdName: invitation.household.name,
      profileName: newProfile.displayName,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Gagal menerima undangan",
    };
  }
}

export async function removeMemberAction(householdId: string, memberProfileId: string) {
  try {
    const member = await prisma.profile.findFirst({
      where: { id: memberProfileId, householdId },
    });

    if (!member) {
      return { success: false, error: "Anggota tidak ditemukan" };
    }

    if (member.role === MemberRole.ADMIN) {
      return { success: false, error: "Admin rumah tangga tidak dapat dikeluarkan" };
    }

    const adminProfile = await prisma.profile.findFirst({
      where: { householdId, role: MemberRole.ADMIN },
    });

    if (!adminProfile) {
      return { success: false, error: "Profil Admin tidak ditemukan" };
    }

    await prisma.$transaction(async (tx) => {
      // Reassign transactions to admin
      await tx.transaction.updateMany({
        where: { createdById: member.id },
        data: { createdById: adminProfile.id },
      });

      // Reassign uploaded documents to admin
      await tx.documentVault.updateMany({
        where: { createdById: member.id },
        data: { createdById: adminProfile.id },
      });

      // Unassign tasks
      await tx.task.updateMany({
        where: { assigneeId: member.id },
        data: { assigneeId: null },
      });

      // Unassign checked items
      await tx.shoppingItem.updateMany({
        where: { checkedById: member.id },
        data: { checkedById: null },
      });

      // Clear or delete invitations used by this member
      await tx.invitation.deleteMany({
        where: { householdId, usedById: member.id },
      });

      // Delete notification channels & logs
      await tx.notificationChannel.deleteMany({
        where: { profileId: member.id },
      });

      await tx.notificationLog.deleteMany({
        where: { profileId: member.id },
      });

      // Delete profile
      await tx.profile.delete({
        where: { id: member.id },
      });
    });

    revalidatePath("/");
    revalidatePath("/settings");
    return { success: true };
  } catch (error: any) {
    console.error("Gagal mengeluarkan anggota:", error);
    return {
      success: false,
      error: error.message || "Gagal mengeluarkan anggota dari rumah tangga",
    };
  }
}

export async function signInAction(email: string, password: string) {
  try {
    const normalizedEmail = email.trim().toLowerCase();
    if (!normalizedEmail || !password) {
      return { success: false, error: "Email dan kata sandi wajib diisi" };
    }

    if (isSupabaseConfigured()) {
      const supabase = await createClient();
      const { error } = await supabase.auth.signInWithPassword({
        email: normalizedEmail,
        password,
      });

      if (error) {
        return { success: false, error: error.message || "Gagal masuk ke sistem" };
      }

      revalidatePath("/");
      return { success: true };
    }

    // Local PostgreSQL authentication
    const profile = await prisma.profile.findUnique({
      where: { email: normalizedEmail },
    });

    if (!profile || !profile.passwordHash || !verifyPassword(password, profile.passwordHash)) {
      return { success: false, error: "Email atau kata sandi salah" };
    }

    await setSessionCookie({
      id: profile.id,
      displayName: profile.displayName,
      role: profile.role,
      householdId: profile.householdId,
      email: normalizedEmail,
    });

    revalidatePath("/");
    return { success: true };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Terjadi kesalahan saat masuk",
    };
  }
}

export async function signUpAction(email: string, password: string, displayName: string) {
  try {
    const normalizedEmail = email.trim().toLowerCase();
    const cleanName = displayName.trim() || "Admin";

    if (!normalizedEmail || !password) {
      return { success: false, error: "Email dan kata sandi wajib diisi" };
    }

    if (password.length < 6) {
      return { success: false, error: "Kata sandi minimal 6 karakter" };
    }

    if (isSupabaseConfigured()) {
      const supabase = await createClient();
      const { data, error } = await supabase.auth.signUp({
        email: normalizedEmail,
        password,
        options: {
          data: {
            display_name: cleanName,
          },
        },
      });

      if (error) {
        return { success: false, error: error.message || "Gagal mendaftarkan akun" };
      }

      revalidatePath("/");
      return {
        success: true,
        needEmailConfirmation: !data.session,
      };
    }

    // Local PostgreSQL registration
    const existing = await prisma.profile.findUnique({
      where: { email: normalizedEmail },
      select: { id: true },
    });

    if (existing) {
      return { success: false, error: "Email sudah terdaftar. Silakan masuk." };
    }

    const profileId = crypto.randomUUID();
    const passwordHash = hashPassword(password);

    const household = await prisma.household.create({
      data: {
        name: `Keluarga ${cleanName}`,
        periodStartDay: 1,
        icalToken: crypto.randomUUID(),
        profiles: {
          create: [
            {
              id: profileId,
              displayName: cleanName,
              email: normalizedEmail,
              passwordHash,
              role: MemberRole.ADMIN,
            },
          ],
        },
        categories: {
          create: [
            { name: "Bahan Makanan", kind: CategoryKind.EXPENSE, icon: "Utensils" },
            { name: "Makan Luar", kind: CategoryKind.EXPENSE, icon: "Coffee" },
            { name: "Transportasi", kind: CategoryKind.EXPENSE, icon: "Car" },
            { name: "Utilitas Rumah", kind: CategoryKind.EXPENSE, icon: "Zap" },
            { name: "Kesehatan", kind: CategoryKind.EXPENSE, icon: "Heart" },
            { name: "Gaji & Pemasukan", kind: CategoryKind.INCOME, icon: "TrendingUp" },
            { name: "Bonus & Proyek", kind: CategoryKind.INCOME, icon: "Gift" },
          ],
        },
        shoppingLists: {
          create: [
            {
              name: "Kebutuhan Dapur & Mingguan",
            },
          ],
        },
      },
    });

    await setSessionCookie({
      id: profileId,
      displayName: cleanName,
      role: MemberRole.ADMIN,
      householdId: household.id,
      email: normalizedEmail,
    });

    revalidatePath("/");
    return {
      success: true,
      needEmailConfirmation: false,
    };
  } catch (error: any) {
    return {
      success: false,
      error: error.message || "Terjadi kesalahan saat mendaftar",
    };
  }
}

export async function signOutAction() {
  try {
    const cookieStore = await cookies();
    cookieStore.delete("omah_session");
    if (isSupabaseConfigured()) {
      const supabase = await createClient();
      await supabase.auth.signOut().catch(() => {});
    }
  } catch (err) {
    console.error("Signout error:", err);
  }
  revalidatePath("/");
  redirect("/login");
}



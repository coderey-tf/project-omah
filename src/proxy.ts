import { createServerClient } from "@supabase/ssr";
import { NextResponse, type NextRequest } from "next/server";

function getSessionSecret(): string | null {
  const secret = process.env.SESSION_SECRET;
  if (secret && secret.length >= 16) return secret;
  if (process.env.NODE_ENV !== "production") {
    return "dev-only-insecure-session-secret-change-me";
  }
  return null;
}

function base64UrlToUint8Array(base64Url: string): Uint8Array {
  const base64 = base64Url.replace(/-/g, "+").replace(/_/g, "/");
  const padded = base64 + "=".repeat((4 - (base64.length % 4)) % 4);
  const binary = atob(padded);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

async function hasValidOmahSession(raw: string | undefined): Promise<boolean> {
  if (!raw) return false;
  const secret = getSessionSecret();
  if (!secret) return false;

  try {
    const decoded = raw.includes("%") ? decodeURIComponent(raw) : raw;
    const dotIdx = decoded.indexOf(".");
    if (dotIdx <= 0) return false;

    const payload = decoded.slice(0, dotIdx);
    const sig = decoded.slice(dotIdx + 1);
    if (!payload || !sig) return false;

    const encoder = new TextEncoder();
    const key = await crypto.subtle.importKey(
      "raw",
      encoder.encode(secret),
      { name: "HMAC", hash: "SHA-256" },
      false,
      ["verify"]
    );

    const isValid = await crypto.subtle.verify(
      "HMAC",
      key,
      base64UrlToUint8Array(sig) as BufferSource,
      encoder.encode(payload)
    );
    return isValid;
  } catch {
    return false;
  }
}

function isValidSupabaseConfig(url: string, anonKey: string): boolean {
  if (!url || !anonKey) return false;
  if (
    anonKey === "placeholder-anon-key" ||
    anonKey === "your-supabase-anon-key" ||
    url.includes("[PROJECT_REF]") ||
    url.includes("placeholder")
  ) {
    return false;
  }
  try {
    const parsed = new URL(url);
    return parsed.protocol === "http:" || parsed.protocol === "https:";
  } catch {
    return false;
  }
}

export async function proxy(request: NextRequest) {
  let supabaseResponse = NextResponse.next({
    request,
  });

  const pathname = request.nextUrl.pathname;
  const isPublicRoute =
    pathname.startsWith("/login") ||
    pathname.startsWith("/invite") ||
    pathname.startsWith("/api/telegram") ||
    pathname.startsWith("/api/whatsapp") ||
    pathname.startsWith("/api/cron") ||
    pathname.startsWith("/api/ical") ||
    pathname.startsWith("/manifest") ||
    pathname.startsWith("/icons") ||
    pathname.startsWith("/favicon.ico");

  // Verify HMAC-signed omah_session cookie
  const omahSessionRaw = request.cookies.get("omah_session")?.value;
  const hasOmahSession = await hasValidOmahSession(omahSessionRaw);

  const supabaseUrl = process.env.NEXT_PUBLIC_SUPABASE_URL;
  const supabaseAnonKey = process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY;

  let hasSupabaseUser = false;

  // If supabase is configured with valid URL and key, check Supabase session
  if (supabaseUrl && supabaseAnonKey && isValidSupabaseConfig(supabaseUrl, supabaseAnonKey)) {
    const supabase = createServerClient(supabaseUrl, supabaseAnonKey, {
      cookies: {
        getAll() {
          return request.cookies.getAll();
        },
        setAll(cookiesToSet) {
          cookiesToSet.forEach(({ name, value }) => request.cookies.set(name, value));
          supabaseResponse = NextResponse.next({
            request,
          });
          cookiesToSet.forEach(({ name, value, options }) =>
            supabaseResponse.cookies.set(name, value, options)
          );
        },
      },
    });

    const {
      data: { user },
    } = await supabase.auth.getUser();

    if (user) hasSupabaseUser = true;
  }

  const isAuthenticated = Boolean(hasOmahSession || hasSupabaseUser);

  if (!isAuthenticated && !isPublicRoute) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    return NextResponse.redirect(url);
  }

  if (isAuthenticated && pathname.startsWith("/login")) {
    const url = request.nextUrl.clone();
    url.pathname = "/";
    return NextResponse.redirect(url);
  }

  return supabaseResponse;
}

export const config = {
  matcher: [
    "/((?!_next/static|_next/image|favicon.ico|.*\\.(?:svg|png|jpg|jpeg|gif|webp)$).*)",
  ],
};

import { LoginForm } from "./login-form";

export const metadata = {
  title: "Masuk — Omahku Sistem Rumah Tangga",
  description: "Masuk ke sistem manajemen rumah tangga privat Omahku",
};

export default function LoginPage() {
  return (
    <div className="min-h-screen bg-canvas flex flex-col items-center justify-center p-4">
      <LoginForm />
    </div>
  );
}

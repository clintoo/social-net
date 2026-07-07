import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useState } from "react";
import { authService } from "@/services/mockApi";
import { useAuthStore } from "@/stores/auth";
import { AuthShell } from "./login";
import { Textarea } from "@/components/ui/textarea";

import { toast } from "sonner";

export const Route = createFileRoute("/register")({
  head: () => ({ meta: [{ title: "Create account — fakebook" }] }),
  component: RegisterPage,
});

function RegisterPage() {
  const [nickname, setNickname] = useState("");
const [aboutMe, setAboutMe] = useState("");
const [avatar, setAvatar] = useState<File | null>(null);
const [avatarPreview, setAvatarPreview] = useState<string | null>(null);
  const [form, setForm] = useState({
    firstName: "",
    lastName: "",
    email: "",
    password: "",
    dateOfBirth: "",
  });
  const [loading, setLoading] = useState(false);
  const signIn = useAuthStore((s) => s.signIn);
  const navigate = useNavigate();

  const minDate = new Date();
  minDate.setFullYear(minDate.getFullYear() - 13);
  const maxDateStr = minDate.toISOString().split("T")[0];
  const handleAvatarChange = (
  e: React.ChangeEvent<HTMLInputElement>
) => {
  const file = e.target.files?.[0];
  if (!file) return;

  setAvatar(file);
  setAvatarPreview(URL.createObjectURL(file));
};

  return (
    <AuthShell title="Create your account" subtitle="Two minutes and you're in.">
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          if (!form.dateOfBirth) {
            toast.error("Date of birth is required");
            return;
          }
          const dob = new Date(form.dateOfBirth);
          const age = new Date().getFullYear() - dob.getFullYear();
          if (age < 13) {
            toast.error("You must be at least 13 years old to create an account");
            return;
          }
          setLoading(true);
          try {
            const { user } = await authService.register({
              ...form,
              nickname,
              aboutMe,
              avatar,
              });
            signIn(user);
            navigate({ to: "/" });
          } catch (err: any) {
            toast.error(err.message || "Failed to create account");
          } finally {
            setLoading(false);
          }
        }}
        className="space-y-4"
      >
        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1.5">
            <Label>First Name</Label>
            <Input value={form.firstName} onChange={(e) => setForm({ ...form, firstName: e.target.value })} required />
          </div>
          <div className="space-y-1.5">
            <Label>Last Name</Label>
            <Input value={form.lastName} onChange={(e) => setForm({ ...form, lastName: e.target.value })} required />
          </div>
        </div>
        <div className="space-y-1.5">
          <Label>Email</Label>
          <Input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
        </div>
        <div className="space-y-1.5">
          <Label>Password</Label>
          <Input type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} required />
        </div>
        <div className="space-y-1.5">
          <Label>Date of Birth</Label>
          <Input type="date" value={form.dateOfBirth} max={maxDateStr}
            onChange={(e) => setForm({ ...form, dateOfBirth: e.target.value })} required />
          <p className="text-xs text-muted-foreground">You must be at least 13 years old</p>
        </div>
        <div className="space-y-1.5">
  <Label>
    Nickname
    <span className="text-xs text-muted-foreground">
      {" "}
      (optional)
    </span>
  </Label>

  <Input
    value={nickname}
    onChange={(e) => setNickname(e.target.value)}
  />
</div>

<div className="space-y-1.5">
  <Label>
    About Me
    <span className="text-xs text-muted-foreground">
      {" "}
      (optional)
    </span>
  </Label>

  <Textarea
    rows={3}
    className="resize-none"
    value={aboutMe}
    onChange={(e) => setAboutMe(e.target.value)}
  />
</div>
<div className="space-y-1.5">
  <Label>
    Avatar
    <span className="text-xs text-muted-foreground">
      {" "}
      (optional)
    </span>
  </Label>

  <div className="flex items-center gap-3">
    {avatarPreview && (
      <img
        src={avatarPreview}
        alt="Avatar preview"
        className="h-12 w-12 rounded-full object-cover border"
      />
    )}

    <Input
      type="file"
      accept="image/*"
      onChange={handleAvatarChange}
    />
  </div>
</div>
        <Button type="submit" className="w-full" disabled={loading}>{loading ? "Creating…" : "Create account"}</Button>
        <p className="text-center text-sm text-muted-foreground">
          Already have an account? <Link to="/login" className="text-primary font-medium hover:underline">Sign in</Link>
        </p>
      </form>
    </AuthShell>
  );
}

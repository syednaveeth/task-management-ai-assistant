import { FormEvent, useState } from 'react';
import { Eye, EyeOff, Lock, Mail, Sparkles } from 'lucide-react';
import stsLogo from '../assets/sts-logo-active.svg';

interface LoginPageProps {
  onLogin: (email: string) => void;
}

const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function LoginPage({ onLogin }: LoginPageProps) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [errors, setErrors] = useState<{ email?: string; password?: string }>({});

  const validate = (): boolean => {
    const nextErrors: { email?: string; password?: string } = {};
    const trimmedEmail = email.trim();

    if (!trimmedEmail) {
      nextErrors.email = 'Email is required';
    } else if (!EMAIL_REGEX.test(trimmedEmail)) {
      nextErrors.email = 'Please enter a valid email address';
    }

    if (!password) {
      nextErrors.password = 'Password is required';
    } else if (password.length < 6) {
      nextErrors.password = 'Password must be at least 6 characters';
    }

    setErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  };

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!validate()) return;
    onLogin(email.trim());
  };

  return (
    <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-gradient-to-br from-[#F8FCFA] via-[#F0FDF4] to-[#E8FAEF] px-4 py-10">
      {/* Subtle dotted grid pattern */}
      <div
        className="pointer-events-none absolute inset-0 opacity-20"
        style={{
          backgroundImage: 'radial-gradient(#16A34A 1px, transparent 1px)',
          backgroundSize: '24px 24px',
        }}
        aria-hidden="true"
      />
      {/* Ambient emerald glow orbs */}
      <div
        className="pointer-events-none absolute -left-24 -top-24 h-96 w-96 rounded-full bg-[#BBF7D0]/45 blur-3xl"
        aria-hidden="true"
      />
      <div
        className="pointer-events-none absolute -bottom-28 -right-24 h-96 w-96 rounded-full bg-[#86EFAC]/25 blur-3xl"
        aria-hidden="true"
      />

      <div className="relative z-10 w-full max-w-lg">
        <div className="flex min-h-[540px] flex-col justify-center rounded-2xl border border-[#BBF7D0] bg-white/95 p-10 shadow-xl shadow-green-900/10 backdrop-blur-sm sm:p-12">
          {/* Logo & Header */}
          <div className="flex flex-col items-center text-center">
            <img
              src={stsLogo}
              alt="SourceTrace"
              className="h-9 w-auto select-none"
            />
            <span className="mt-5 inline-flex items-center gap-1.5 rounded-full border border-[#BBF7D0] bg-[#DCFCE7] px-3.5 py-1 text-xs font-semibold text-[#166534]">
              <Sparkles className="h-3.5 w-3.5 text-[#16A34A]" />
              Task Management &amp; AI Assistant
            </span>
            <h1 className="mt-5 text-[28px] font-bold tracking-tight text-[#0F172A]">
              Sign in to your workspace
            </h1>
            <p className="mt-1.5 text-[15px] text-[#475569]">
              Enter your email and password to continue
            </p>
          </div>

          {/* Login Form */}
          <form onSubmit={handleSubmit} noValidate className="mt-8 space-y-6">
            <div>
              <label htmlFor="login-email" className="block text-sm font-medium text-[#0F172A]">
                Email address
              </label>
              <div className="relative mt-1.5">
                <Mail className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#475569]" />
                <input
                  id="login-email"
                  type="email"
                  autoComplete="email"
                  value={email}
                  onChange={(e) => {
                    setEmail(e.target.value);
                    if (errors.email) setErrors((prev) => ({ ...prev, email: undefined }));
                  }}
                  placeholder="Enter your email"
                  className={`min-h-[48px] w-full rounded-xl border bg-white py-3 pl-10 pr-3.5 text-[15px] text-[#0F172A] transition placeholder:text-[#475569]/60 focus:outline-none focus:ring-2 ${
                    errors.email
                      ? 'border-red-300 focus:border-red-500 focus:ring-red-500/20'
                      : 'border-[#E2E8F0] focus:border-[#16A34A] focus:ring-green-500/30'
                  }`}
                />
              </div>
              {errors.email && <p className="mt-1.5 text-xs font-medium text-red-600">{errors.email}</p>}
            </div>

            <div>
              <label htmlFor="login-password" className="block text-sm font-medium text-[#0F172A]">
                Password
              </label>
              <div className="relative mt-1.5">
                <Lock className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#475569]" />
                <input
                  id="login-password"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => {
                    setPassword(e.target.value);
                    if (errors.password) setErrors((prev) => ({ ...prev, password: undefined }));
                  }}
                  placeholder="Enter at least 6 characters"
                  className={`min-h-[48px] w-full rounded-xl border bg-white py-3 pl-10 pr-11 text-[15px] text-[#0F172A] transition placeholder:text-[#475569]/60 focus:outline-none focus:ring-2 ${
                    errors.password
                      ? 'border-red-300 focus:border-red-500 focus:ring-red-500/20'
                      : 'border-[#E2E8F0] focus:border-[#16A34A] focus:ring-green-500/30'
                  }`}
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((prev) => !prev)}
                  aria-label={showPassword ? 'Hide password' : 'Show password'}
                  className="absolute right-3 top-1/2 -translate-y-1/2 rounded-lg p-1 text-[#475569] transition hover:bg-[#F6FAF7] hover:text-[#0F172A]"
                >
                  {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
              </div>
              {errors.password && (
                <p className="mt-1.5 text-xs font-medium text-red-600">{errors.password}</p>
              )}
            </div>

            <button
              type="submit"
              className="min-h-[48px] w-full rounded-xl bg-[#16A34A] px-4 py-3 text-[15px] font-semibold text-white shadow-sm transition-all duration-150 hover:bg-[#15803D] active:scale-[0.99]"
            >
              Sign In
            </button>
          </form>
        </div>

        <p className="mt-5 text-center text-xs font-medium text-[#166534]/85">
          Powered by <span className="font-bold text-[#14532D]">SourceTrace</span> • Task Management &amp; AI Assistant
        </p>
      </div>
    </div>
  );
}

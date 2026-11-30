import { useState, type FormEvent } from "react";
import { Navigate, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

export function LoginPage() {
  const { isAuthenticated, login, register } = useAuth();
  const navigate = useNavigate();

  const [isRegisterMode, setIsRegisterMode] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  if (isAuthenticated) {
    return <Navigate to="/" replace />;
  }

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setErrorMsg(null);
    setSubmitting(true);

    try {
      if (isRegisterMode) {
        await register(email, password);
      } else {
        await login(email, password);
      }
      navigate("/", { replace: true });
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Không thể kết nối tới server");
    } finally {
      setSubmitting(false);
    }
  };

  const toggleMode = () => {
    setIsRegisterMode((prev) => !prev);
    setErrorMsg(null);
  };

  return (
    <div className="auth-page">
      <main className="auth-card">
        <div className="brand">
          <span className="brand-badge">TF</span>
          <div>
            <h1>TicketFlow</h1>
            <p className="subtitle">
              {isRegisterMode ? "Tạo tài khoản mới" : "Đăng nhập hệ thống"}
            </p>
          </div>
        </div>

        {errorMsg && (
          <div className="error-banner" role="alert">
            {errorMsg}
          </div>
        )}

        <form onSubmit={handleSubmit} className="auth-form">
          <div className="form-group">
            <label htmlFor="email">Email</label>
            <input
              type="email"
              id="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="alice@ticketflow.dev"
              autoComplete="email"
            />
          </div>

          <div className="form-group">
            <label htmlFor="password">Mật khẩu</label>
            <input
              type="password"
              id="password"
              required
              minLength={isRegisterMode ? 8 : 1}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder={isRegisterMode ? "Tối thiểu 8 ký tự" : "Nhập mật khẩu"}
              autoComplete={isRegisterMode ? "new-password" : "current-password"}
            />
          </div>

          <button type="submit" className="btn btn-primary btn-full" disabled={submitting}>
            {submitting
              ? "Đang xử lý..."
              : isRegisterMode
                ? "Đăng ký"
                : "Đăng nhập"}
          </button>
        </form>

        <p className="auth-footer">
          {isRegisterMode ? "Đã có tài khoản? " : "Chưa có tài khoản? "}
          <button type="button" className="link-btn" onClick={toggleMode}>
            {isRegisterMode ? "Đăng nhập" : "Đăng ký ngay"}
          </button>
        </p>
      </main>
    </div>
  );
}

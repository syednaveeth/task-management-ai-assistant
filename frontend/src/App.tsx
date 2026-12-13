import { useState } from 'react';
import { LoginPage } from './pages/LoginPage';
import { TasksPage } from './pages/TasksPage';

const AUTH_STORAGE_KEY = 'st_auth_email';

export function App() {
  const [userEmail, setUserEmail] = useState<string | null>(() => {
    return localStorage.getItem(AUTH_STORAGE_KEY);
  });

  const handleLogin = (email: string) => {
    localStorage.setItem(AUTH_STORAGE_KEY, email);
    setUserEmail(email);
  };

  const handleLogout = () => {
    localStorage.removeItem(AUTH_STORAGE_KEY);
    setUserEmail(null);
  };

  if (!userEmail) {
    return <LoginPage onLogin={handleLogin} />;
  }

  return <TasksPage onLogout={handleLogout} />;
}

export default App;

import { Navigate, Route, Routes } from "react-router-dom";

import { AppShell } from "@/components/AppShell";
import { ProtectedRoute } from "@/auth/ProtectedRoute";
import { LoginPage } from "@/routes/LoginPage";
import { NotFoundPage } from "@/routes/NotFoundPage";
import { ReviewCreatePage } from "@/routes/ReviewCreatePage";
import { ReviewDetailPage } from "@/routes/ReviewDetailPage";
import { ReviewEditPage } from "@/routes/ReviewEditPage";
import { ReviewsListPage } from "@/routes/ReviewsListPage";
import { SignupPage } from "@/routes/SignupPage";
import { UserProfilePage } from "@/routes/UserProfilePage";
import { UsersListPage } from "@/routes/UsersListPage";

export function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/reviews" replace />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/signup" element={<SignupPage />} />
      <Route
        element={
          <ProtectedRoute>
            <AppShell />
          </ProtectedRoute>
        }
      >
        <Route path="/reviews" element={<ReviewsListPage />} />
        <Route path="/reviews/new" element={<ReviewCreatePage />} />
        <Route path="/reviews/:id" element={<ReviewDetailPage />} />
        <Route path="/reviews/:id/edit" element={<ReviewEditPage />} />
        <Route path="/users" element={<UsersListPage />} />
        <Route path="/users/:id" element={<UserProfilePage />} />
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}

import { Routes, Route, Navigate } from 'react-router-dom';
import ShareView from './pages/ShareView';
import CollectView from './pages/CollectView';
import AdminLogin from './pages/AdminLogin';
import AdminDashboard from './pages/AdminDashboard';

export default function App() {
  return (
    <Routes>
      <Route path="/s/:code" element={<ShareView />} />
      <Route path="/c/:code" element={<CollectView />} />
      <Route path="/admin/login" element={<AdminLogin />} />
      <Route path="/admin" element={<AdminDashboard />} />
      <Route path="*" element={<Navigate to="/admin" replace />} />
    </Routes>
  );
}

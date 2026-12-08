import {
  BrowserRouter as Router,
  Navigate,
  Route,
  Routes,
  useLocation
} from 'react-router-dom';
import DashboardScreen from '../screens/Dashboard';
import LoginScreen from '../screens/Auth/Login';
import NotFoundScreen from '../screens/NotFound';
import PublicRoute from './PublicRoute';
import { lazy, Suspense } from 'react';
import { Spin } from 'antd';
import PrivateRoute from './PrivateRoute';
import AppLayout from '../screens/Layout/AppLayout';
import TryoutScreen from '../screens/Tryout';
import RegisterScreen from '../screens/Auth/Register';
import ForgotPasswordScreen from '../screens/Auth/ForgotPassword';
import TryoutRoute from './TryoutRoute';

// Loaded on demand: it carries the chart library.
const ParticipantDashboard = lazy(
  () => import('../screens/ParticipantDashboard')
);
import HomeScreen from '../screens/Home';
import ELibraryScreen from '../screens/ELibrary';
import ReadScreen from '../screens/ELibrary/Read';
import ProgramScreen from '../screens/Program';
import RegisterProgramScreen from '../screens/Program/Register';
import BankSoalScreen from '../screens/BankSoal';
import LearningVideoScreen from '../screens/LearningVideo';
import MyTryoutScoreScreen from '../screens/Tryout/MyScore';
import ProfileScreen from '../screens/Profile';
import PackagesScreen, { CurrentPackagesRedirect } from '../screens/Packages';
import MyOrdersScreen from '../screens/Orders';
import OrderDetailScreen from '../screens/Orders/Detail';
import SKDResultScreen from '../screens/Tryout/SKDResult';
import SKDLeaderboardScreen from '../screens/Tryout/SKDLeaderboard';
import NotificationsScreen from '../screens/Notifications';
import TestimonialsScreen from '../screens/Testimonials';
import InformationScreen from '../screens/Information';
import InformationDetailScreen from '../screens/Information/Detail';
import TryoutReviewScreen from '../screens/Tryout/Review';
import MyProgramScreen from '../screens/MyProgram';
import CertificateScreen from '../screens/Certificate';
import TutorScreen from '../screens/Tutor';
import TutorReviewScreen from '../screens/Tutor/Review';
import { useAuthUser } from 'react-auth-kit';

/** Tutors have no participant dashboard: their home is the tutor page. */
const DashboardForRole = () => {
  const auth = useAuthUser();
  if (auth()?.role === 'tutor') return <Navigate to="/tutor" replace />;
  return <ParticipantDashboard />;
};

const FormasiRedirect = () => {
  const { search } = useLocation();
  return <Navigate to={`/${search}#formasi-cpns`} replace />;
};

const RootNavigator = () => {
  return (
    <Router>
      <Routes>
        <Route
          path="/login"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <LoginScreen />
              </Suspense>
            </PublicRoute>
          }
        />
        <Route
          path="/register"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <RegisterScreen />
              </Suspense>
            </PublicRoute>
          }
        />
        <Route
          path="/forgot-password"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <ForgotPasswordScreen />
              </Suspense>
            </PublicRoute>
          }
        />
        <Route
          path="/library"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <ELibraryScreen />
              </Suspense>
            </PublicRoute>
          }
        />
        <Route
          path="/library/:id/read"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <ReadScreen />
              </Suspense>
            </PublicRoute>
          }
        />
        <Route path="*" element={<NotFoundScreen />} />

        <Route path="/" element={<HomeScreen />} />

        <Route element={<AppLayout />}>
          <Route
            path="/bank-soal/utbk"
            element={<BankSoalScreen category="utbk" />}
          />
          <Route
            path="/bank-soal/skd-cpns"
            element={<BankSoalScreen category="skd" />}
          />
          <Route
            path="/dashboard"
            element={
              <PrivateRoute loginPath="/login">
                <DashboardForRole />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout"
            element={
              <PrivateRoute loginPath="/login">
                <DashboardScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/program"
            element={
              <PrivateRoute loginPath="/login">
                <ProgramScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/program/:programId/register"
            element={
              <PrivateRoute loginPath="/login">
                <RegisterProgramScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/learning-video"
            element={
              <PrivateRoute loginPath="/login">
                <LearningVideoScreen />
              </PrivateRoute>
            }
          />

          {/* Price lists are public so links from ads work without login. */}
          <Route path="/informasi" element={<InformationScreen />} />
          {/* The formations live in the landing page section; old links keep their filters. */}
          <Route path="/formasi-cpns-2026" element={<FormasiRedirect />} />
          <Route
            path="/informasi/:slug"
            element={<InformationDetailScreen />}
          />
          <Route path="/paket" element={<CurrentPackagesRedirect />} />
          <Route
            path="/program/:programId/paket"
            element={<PackagesScreen />}
          />
          <Route path="/sertifikat/:number" element={<CertificateScreen />} />

          <Route
            path="/program-saya"
            element={
              <PrivateRoute loginPath="/login">
                <MyProgramScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/pesanan"
            element={
              <PrivateRoute loginPath="/login">
                <MyOrdersScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/pesanan/:orderNumber"
            element={
              <PrivateRoute loginPath="/login">
                <OrderDetailScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/testimoni"
            element={
              <PrivateRoute loginPath="/login">
                <TestimonialsScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tutor"
            element={
              <PrivateRoute loginPath="/login">
                <TutorScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tutor/tryout/:id"
            element={
              <PrivateRoute loginPath="/login">
                <TutorReviewScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/notifikasi"
            element={
              <PrivateRoute loginPath="/login">
                <NotificationsScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout/:id/peringkat"
            element={
              <PrivateRoute loginPath="/login">
                <SKDLeaderboardScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout/:id/hasil-skd"
            element={
              <PrivateRoute loginPath="/login">
                <SKDResultScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout/:id/pembahasan"
            element={
              <PrivateRoute loginPath="/login">
                <TryoutReviewScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/profile"
            element={
              <PrivateRoute loginPath="/login">
                <ProfileScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout/:id/my-score"
            element={
              <PrivateRoute loginPath="/login">
                <MyTryoutScoreScreen />
              </PrivateRoute>
            }
          />
        </Route>

        <Route
          path="/tryout/:id/:type/:qNumber"
          element={
            <TryoutRoute loginPath="/tryout">
              <TryoutScreen />
            </TryoutRoute>
          }
        />
      </Routes>
    </Router>
  );
};

export default RootNavigator;

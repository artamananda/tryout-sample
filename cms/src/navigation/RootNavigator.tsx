import { BrowserRouter as Router, Navigate, Route, Routes } from "react-router-dom";
import DashboardScreen from "../screens/Dashboard";
import LoginScreen from "../screens/Login";
import NotFoundScreen from "../screens/NotFound";
import PublicRoute from "./PublicRoute";
import { Suspense } from "react";
import { Spin } from "antd";
import PrivateRoute from "./PrivateRoute";
import AppLayout from "../screens/Layout/AppLayout";
import TryoutScreen from "../screens/Tryout";
import TryoutResultScreen from "../screens/TryoutResult";
import FormKpu from "../components/Tryout/FormKpu";
import FormPpu from "../components/Tryout/FormPpu";
import FormPbm from "../components/Tryout/FormPbm";
import FormPku from "../components/Tryout/FormPku";
import FormInd from "../components/Tryout/FormInd";
import FormIng from "../components/Tryout/FormIng";
import FormMtk from "../components/Tryout/FormMtk";
import ResultTable from "../components/TryoutResult/ResultTable";
import ResultScore from "../components/TryoutResult/ResultScore";
import QuestionPage from "../screens/Question";
import EditTryoutScreen from "../screens/Tryout/Edit";
import ListAdminScreen from "../screens/ListAdmin";
import ListUserScreen from "../screens/ListUser";
import ListProgramScreen from "../screens/ListProgram";
import ListProgramStudentScreen from "../screens/ListProgram/ListProgramStudent/ProgramStudent";
import EditProgramScreen from "../screens/ListProgram/Edit";
import BankSoalScreen from "../screens/BankSoal";
import AIChatScreen from "../screens/AIChat";
import LearningVideoScreen from "../screens/LearningVideo";
import LLMConfigScreen from "../screens/LLMConfig";
import EbookScreen from "../screens/Ebook";
import PackagesScreen from "../screens/Packages";
import OrdersScreen from "../screens/Orders";
import SKDRankingScreen from "../screens/TryoutResult/SKDRanking";
import LiveClassesScreen from "../screens/ProgramOps/LiveClasses";
import MentoringScreen from "../screens/ProgramOps/Mentoring";
import TutorFeesScreen from "../screens/ProgramOps/TutorFees";
import GuaranteeScreen from "../screens/ProgramOps/Guarantee";
import BlastScreen from "../screens/Blast";
import TestimonialsScreen from "../screens/Testimonials";
import InformationScreen from "../screens/Information";
import GalleryScreen from "../screens/Gallery";
import TeamScreen from "../screens/Team";
import TutorsScreen from "../screens/Tutors";
import FormasiCPNSScreen from "../screens/FormasiCPNS";

const RootNavigator = () => {
  return (
    <Router>
      <Routes>
        <Route
          path="/"
          element={
            <PublicRoute>
              <Suspense fallback={<Spin spinning={true} />}>
                <LoginScreen />
              </Suspense>
            </PublicRoute>
          }
        />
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
        <Route path="*" element={<NotFoundScreen />} />

        <Route element={<AppLayout />}>
          <Route
            path="/dashboard"
            element={
              <PrivateRoute loginPath="/login">
                <DashboardScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/bank-soal/utbk"
            element={
              <PrivateRoute loginPath="/login">
                <BankSoalScreen category="utbk" />
              </PrivateRoute>
            }
          />
          <Route
            path="/bank-soal/skd-cpns"
            element={
              <PrivateRoute loginPath="/login">
                <BankSoalScreen category="skd" />
              </PrivateRoute>
            }
          />
          <Route
            path="/settings/llm-config"
            element={
              <PrivateRoute loginPath="/login">
                <LLMConfigScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/ai-generator"
            element={
              <PrivateRoute loginPath="/login">
                <AIChatScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout"
            element={
              <PrivateRoute loginPath="/login">
                <TryoutScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/add"
            element={
              <PrivateRoute loginPath="/login">
                <EditTryoutScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/question"
            element={
              <PrivateRoute loginPath="/login">
                <EditTryoutScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/question/:questionType"
            element={
              <PrivateRoute loginPath="/login">
                <QuestionPage />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout/:tryoutId/create/question/kpu"
            element={
              <PrivateRoute loginPath="/login">
                <FormKpu />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/ppu"
            element={
              <PrivateRoute loginPath="/login">
                <FormPpu />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/pbm"
            element={
              <PrivateRoute loginPath="/login">
                <FormPbm />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/pku"
            element={
              <PrivateRoute loginPath="/login">
                <FormPku />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/ind"
            element={
              <PrivateRoute loginPath="/login">
                <FormInd />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/ing"
            element={
              <PrivateRoute loginPath="/login">
                <FormIng />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:tryoutId/create/question/mtk"
            element={
              <PrivateRoute loginPath="/login">
                <FormMtk />
              </PrivateRoute>
            }
          />

          <Route
            path="/tryout-result"
            element={
              <PrivateRoute loginPath="/login">
                <TryoutResultScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout-result/:id"
            element={
              <PrivateRoute loginPath="/login">
                <ResultTable />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout-score/:id"
            element={
              <PrivateRoute loginPath="/login">
                <ResultScore />
              </PrivateRoute>
            }
          />

          <Route
            path="/role/admins"
            element={
              <PrivateRoute loginPath="/login">
                <ListAdminScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/role/users"
            element={
              <PrivateRoute loginPath="/login">
                <ListUserScreen />
              </PrivateRoute>
            }
          />

          <Route
            path="/program"
            element={
              <PrivateRoute loginPath="/login">
                <ListProgramScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/add"
            element={
              <PrivateRoute loginPath="/login">
                <EditProgramScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/edit"
            element={
              <PrivateRoute loginPath="/login">
                <EditProgramScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/students"
            element={
              <PrivateRoute loginPath="/login">
                <ListProgramStudentScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/packages"
            element={
              <PrivateRoute loginPath="/login">
                <PackagesScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/classes"
            element={
              <PrivateRoute loginPath="/login">
                <LiveClassesScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/mentoring"
            element={
              <PrivateRoute loginPath="/login">
                <MentoringScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/program/:programId/tutor-fees"
            element={
              <PrivateRoute loginPath="/login">
                <TutorFeesScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/guarantee-claims"
            element={
              <PrivateRoute loginPath="/login">
                <GuaranteeScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/testimonials"
            element={
              <PrivateRoute loginPath="/login">
                <TestimonialsScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/gallery"
            element={
              <PrivateRoute loginPath="/login">
                <GalleryScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tutors"
            element={
              <PrivateRoute loginPath="/login">
                <TutorsScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/team"
            element={
              <PrivateRoute loginPath="/login">
                <TeamScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/formasi-cpns"
            element={
              <PrivateRoute loginPath="/login">
                <FormasiCPNSScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/information"
            element={
              <PrivateRoute loginPath="/login">
                <InformationScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/blast"
            element={
              <PrivateRoute loginPath="/login">
                <BlastScreen />
              </PrivateRoute>
            }
          />
          {/* The weekly email settings now live in the Blast page. */}
          <Route path="/weekly-report" element={<Navigate to="/blast?tab=weekly" replace />} />
          <Route
            path="/orders"
            element={
              <PrivateRoute loginPath="/login">
                <OrdersScreen />
              </PrivateRoute>
            }
          />
          <Route
            path="/tryout/:id/skd-ranking"
            element={
              <PrivateRoute loginPath="/login">
                <SKDRankingScreen />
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

          <Route
            path="/ebook"
            element={
              <PrivateRoute loginPath="/login">
                <EbookScreen />
              </PrivateRoute>
            }
          />
        </Route>
      </Routes>
    </Router>
  );
};

export default RootNavigator;

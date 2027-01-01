import { SignInPage } from "./features/auth/pages/SignInPage";
import { HomePage } from "./features/home/pages/HomePage";

const isSignIn = /^\/sign-in\/*$/.test(location.pathname);

export function App() {
  return <main>{isSignIn ? <SignInPage /> : <HomePage />}</main>;
}

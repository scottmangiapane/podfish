import AuthPage from "@/components/AuthPage";
import SignInLink from "@/components/SignInLink";
import Text from "@/components/Text";

export default function NotFound() {
  return (
    <AuthPage title="Page not found">
      <Text>The link may be wrong or out of date.</Text>
      <SignInLink />
    </AuthPage>
  );
}

import TextLink from "@/components/TextLink";
import { session } from "@/session";

/** For pages that can be opened either way. The router ignores links to pages that someone can't open. */
export default function SignInLink() {
  const isSignedIn = session.use(({ user }) => user !== null);
  return isSignedIn
    ? <TextLink href="/" label="Go to your podcasts" replace />
    : <TextLink href="/sign-in" label="Go to sign in" replace />;
}

import Text from "@/components/Text";

interface TProps {
  error?: unknown;
  text?: string;
}

/** Announces the result of an action, including to screen readers. */
export default function Message({ error, text }: TProps) {
  if (!error && !text) return null;
  return (
    <Text accessibilityLiveRegion="polite" color={error ? "danger" : "text"} role="alert">
      {error ? (error instanceof Error ? error.message : "Something went wrong") : text}
    </Text>
  );
}

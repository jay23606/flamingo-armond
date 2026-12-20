import Link from "next/link";
import { ErrorBanner } from "@/components/ui/error-banner";

// Callers use different next-intl namespaces, so they pass translated strings.
type AuthErrorBannerProps = {
  testId: string;
  message: string;
  signInLabel: string;
  className?: string;
};

export function AuthErrorBanner({ testId, message, signInLabel, className }: AuthErrorBannerProps) {
  return (
    <ErrorBanner className={className} data-testid={testId}>
      <span>{message}</span>{" "}
      <Link href="/login" className="underline">
        {signInLabel}
      </Link>
      .
    </ErrorBanner>
  );
}

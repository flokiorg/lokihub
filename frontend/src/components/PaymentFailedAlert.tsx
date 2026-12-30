import { TriangleAlertIcon } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "src/components/ui/alert";

export function PaymentFailedAlert({
  errorMessage,
}: {
  invoice: string;
  errorMessage: string;
}) {
  return (
    <Alert>
      <TriangleAlertIcon className="h-4 w-4" />
      <AlertTitle>Payment Failed</AlertTitle>
      <AlertDescription>
        <p>{errorMessage}</p>
        <p>
          Try the payment again, or review our FAQ.
        </p>
      </AlertDescription>
    </Alert>
  );
}

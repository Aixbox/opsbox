import { AlertDialog, Button } from "@heroui/react";
import { useEffect, useState } from "react";
import { desktopApi, type NotificationReview } from "~/lib/api/desktop";

function readable(value: string) {
  return value.replace(/[\p{Cc}\p{Cf}]/gu, (char) =>
    char === "\n" ? char : `\\u${char.charCodeAt(0).toString(16).padStart(4, "0")}`,
  );
}

export function NotificationReviewDialog() {
  const [review, setReview] = useState<NotificationReview | null>(null);
  useEffect(() => desktopApi.watchReview(setReview), []);
  if (!review) return null;
  const submission = review.id === 0;
  const answer = (accepted: boolean) => desktopApi.answerReview(review.key, accepted);
  return (
    <AlertDialog.Backdrop key={review.key} isOpen onOpenChange={(open) => { if (!open) answer(false); }}>
      <AlertDialog.Container>
        <AlertDialog.Dialog className="w-full sm:max-w-2xl">
          <AlertDialog.Header>
            <AlertDialog.Heading>
              {submission ? "确认提交" : `批准 #${review.id}`} · {review.operation}
            </AlertDialog.Heading>
          </AlertDialog.Header>
          <AlertDialog.Body className="min-w-0 space-y-3">
            <p className="break-all font-medium">连接：<bdi>{readable(review.connection)}</bdi></p>
            <pre dir="ltr" className="max-h-[45vh] overflow-auto rounded-lg bg-default p-3 font-mono text-sm break-all whitespace-pre-wrap">
              {readable(review.details)}
            </pre>
            <p className="text-sm text-muted">
              {submission ? "仅提交到待批准队列，批准后才会执行。" : "批准后将允许此操作。取消会保留待批状态。"}
            </p>
          </AlertDialog.Body>
          <AlertDialog.Footer>
            <Button variant="secondary" onPress={() => answer(false)}>取消</Button>
            <Button onPress={() => answer(true)}>{submission ? "送交审批" : "确认批准"}</Button>
          </AlertDialog.Footer>
        </AlertDialog.Dialog>
      </AlertDialog.Container>
    </AlertDialog.Backdrop>
  );
}

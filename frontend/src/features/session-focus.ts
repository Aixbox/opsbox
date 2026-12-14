import { createContext, useContext, useState } from "react";
import type { SessionTarget } from "~/lib/api/desktop";

export const SessionFocus = createContext<{
  target: SessionTarget | null;
  dismiss: () => void;
}>({ target: null, dismiss: () => {} });

export function useSessionDrawer<T extends { id: number }>(module: SessionTarget["module"], items?: T[]) {
  const { target, dismiss } = useContext(SessionFocus);
  const [manual, setManual] = useState<T | null>(null);
  const focus = target?.module === module ? target : null;
  const connection = focus ? items?.find((item) => item.id === focus.connectionId) : manual;
  function open(item: T | null) {
    dismiss();
    setManual(item);
  }
  return { connection, focus, open };
}

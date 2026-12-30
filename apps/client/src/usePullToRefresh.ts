import { useState } from "react";

/** Only shows the spinner after someone pulls, since lists also reload by themselves. */
export function usePullToRefresh(refresh: () => Promise<unknown>) {
  const [refreshing, setRefreshing] = useState(false);

  function onRefresh() {
    setRefreshing(true);
    void refresh().finally(() => setRefreshing(false));
  }

  return { onRefresh, refreshing };
}

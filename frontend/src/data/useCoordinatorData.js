import { useCallback, useEffect, useState } from "react";
import { apiRequest } from "./apiClient";

const EMPTY_DATA = {
  posko: null,
  volunteers: [],
  reports: [],
  incidents: [],
  tasks: [],
  accessRoutes: [],
  targetLocations: [],
};

export function useCoordinatorData(enabled, identity) {
  const [result, setResult] = useState({ identity: null, data: EMPTY_DATA, error: "" });
  const [reloadKey, setReloadKey] = useState(0);
  const refresh = useCallback(() => setReloadKey((key) => key + 1), []);

  useEffect(() => {
    if (!enabled || !identity) {
      return undefined;
    }

    const controller = new AbortController();
    const options = { signal: controller.signal };
    Promise.all([
      apiRequest("/api/coordinator/posko", options),
      apiRequest("/api/coordinator/volunteers?status=all", options),
      apiRequest("/api/coordinator/road-reports?status=all", options),
      apiRequest("/api/coordinator/incidents", options),
      apiRequest("/api/coordinator/tasks", options),
      apiRequest("/api/coordinator/access-routes", options),
      apiRequest("/api/coordinator/target-locations", options),
    ])
      .then(([posko, volunteers, reports, incidents, tasks, accessRoutes, targetLocations]) => {
        if (controller.signal.aborted) return;
        setResult({
          identity,
          data: { posko, volunteers, reports, incidents, tasks, accessRoutes, targetLocations },
          error: "",
        });
      })
      .catch((requestError) => {
        if (!controller.signal.aborted) setResult({ identity, data: EMPTY_DATA, error: requestError.message });
      });

    return () => controller.abort();
  }, [enabled, identity, reloadKey]);

  const current = enabled && result.identity === identity
    ? result
    : { data: EMPTY_DATA, error: "" };
  return { ...current.data, error: current.error, refresh };
}

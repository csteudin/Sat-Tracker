interface HealthResponse {
  status: string;
  version: string;
}

async function fetchHealth(): Promise<HealthResponse> {
  const response = await fetch("/api/healthz");
  if (!response.ok) {
    throw new Error('HTTP ${response.status}');
  }
  return (await response.json() as HealthResponse)
}

async function main(): Promise<void> {
  const app = document.querySelector<HTMLDivElement>("#app");
  if (app == null)  {
    throw new Error('#app not found');
  }

  try {
    const health = await fetchHealth();
    app.textContent = `API status: ${health.status}, version: ${health.version}`;
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    app.textContent = `Error: ${message}`;
  }
}

main();
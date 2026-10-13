import { useEffect, useState } from "react";

type Health = "loading" | "ok" | "down";

export function App() {
	const [health, setHealth] = useState<Health>("loading");

	useEffect(() => {
		const controller = new AbortController();
		fetch("/healthz", { signal: controller.signal })
			.then((res) => setHealth(res.ok ? "ok" : "down"))
			.catch(() => {
				if (!controller.signal.aborted) {
					setHealth("down");
				}
			});
		return () => controller.abort();
	}, []);

	return (
		<main className="mx-auto max-w-2xl p-8">
			<h1 className="text-3xl font-semibold">demo</h1>
			<p className="mt-2 text-neutral-600">API: {health}</p>
		</main>
	);
}

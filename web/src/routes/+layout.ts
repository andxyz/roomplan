import { noAnswer } from '#lib/api.ts';
import type { LayoutLoad } from './$types';

export const ssr = false; // only the browser has the trip

export const load: LayoutLoad = async ({ fetch }) => {
	const response = await fetch('/api/version').catch(() => null);
	if (!response?.ok) return { version: noAnswer, missing: true };
	return { version: ((await response.json()) as { version: string }).version, missing: false };
};

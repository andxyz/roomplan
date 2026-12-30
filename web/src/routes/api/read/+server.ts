import { answer } from '#lib/server/answer.ts';
import { read } from '#lib/server/roomplan.ts';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request }) => {
	const { text } = (await request.json()) as { text: string };
	return answer(() => read(text));
};

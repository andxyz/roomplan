import type { Plan } from '#lib/plan.ts';
import type { Action } from '#lib/rooms.ts';
import { answer } from '#lib/server/answer.ts';
import { solve } from '#lib/server/roomplan.ts';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request }) => {
	const { plan, action } = (await request.json()) as { plan: Plan; action: Action };
	return answer(() => solve(plan, action));
};

import { RoomplanError } from './roomplan.ts';

export async function answer(work: () => Promise<unknown>): Promise<Response> {
	try {
		return Response.json(await work());
	} catch (error) {
		if (error instanceof RoomplanError) return Response.json({ lines: error.lines }, { status: 422 });
		throw error;
	}
}

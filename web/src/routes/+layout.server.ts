import { RoomplanError, version } from '#lib/server/roomplan.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async () => {
	try {
		return { version: await version(), missing: false };
	} catch (error) {
		if (error instanceof RoomplanError) return { version: error.message, missing: true };
		throw error;
	}
};

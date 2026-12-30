import type { Locator } from '@playwright/test';

export const exampleStudents =
	'Avery Blake Casey Devon Emery Finley Gray Harper Indigo Jordan Kai Logan Morgan Noel Oakley Parker Quinn Riley Sage Taylor Winter'.split(
		' '
	);

// The clipboard of a browser needs a permission, so this sends the event that a paste gives.
export async function paste(input: Locator, text: string) {
	await input.evaluate((element, text) => {
		const clipboardData = new DataTransfer();
		clipboardData.setData('text/plain', text);
		element.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
	}, text);
}

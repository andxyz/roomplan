import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import type { Page } from '@playwright/test';
import { bin, expect, test } from './app.ts';
import { downloadPlan, exampleStudents, openPlan, paste } from './steps.ts';

async function enterClass(page: Page) {
	await page.goto('/');
	await page.getByRole('textbox', { name: 'Name' }).fill('Winter "ski" trip');
	await page.getByRole('link', { name: 'Next: Students' }).click();
	await paste(page.getByLabel('Add a name, or paste a list'), exampleStudents.join('\n'));
}

test('a draft goes to a file and comes back in a new tab', async ({ page, context }) => {
	await enterClass(page);
	const { path, name } = await downloadPlan(page);
	expect(name).toMatch(/^\d{4}-\d{2}-roomplan_[a-z0-9]{6}\.toml$/);
	await expect(page.getByRole('button', { name: 'Downloaded' })).toBeVisible();
	const checked = execFileSync(bin, ['validate', path], { encoding: 'utf8' });
	expect(checked).toContain('is a draft. Students: 21. Hotels: 0.');

	const tab = await context.newPage();
	await tab.goto('/');
	await openPlan(tab, path);
	await expect(tab.getByRole('listitem')).toHaveText([/Add at least one hotel\./]);
	await tab.getByRole('link', { name: 'Trip' }).click();
	await expect(tab.getByLabel('Name')).toHaveValue('Winter "ski" trip');
	await tab.getByRole('link', { name: 'Students' }).first().click();
	await expect(tab.getByRole('listitem')).toHaveCount(21);
	expect(readFileSync((await downloadPlan(tab, 'Downloaded')).path, 'utf8')).toBe(readFileSync(path, 'utf8'));

	await tab.getByLabel('Student 3', { exact: true }).fill('Cassie');
	await expect(tab.getByRole('button', { name: 'Download plan file' })).toBeVisible();
});

test('the page asks before it replaces changes', async ({ page }) => {
	await enterClass(page);
	let questions = 0;
	page.on('dialog', async (dialog) => {
		questions++;
		if (questions === 1) await dialog.dismiss();
		else await dialog.accept();
	});
	await openPlan(page, '../testdata/example.toml');
	await expect.poll(() => questions).toBe(1);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Students');
	await openPlan(page, '../testdata/example-rooms.toml');
	await expect(page.getByText('Everyone gets new roommates')).toBeVisible();
	await Promise.all([page.waitForResponse('**/api/read'), openPlan(page, '../testdata/example-rooms.toml')]);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Winter trip');
	expect(questions).toBe(2);
});

test('a file that the CLI cannot read shows the line of the error', async ({ page }) => {
	await page.goto('/');
	await openPlan(page, {
		name: 'broken.toml',
		mimeType: 'application/toml',
		buffer: Buffer.from('schema = 1\nname = Winter\n')
	});
	await expect(page.getByText('Roomplan cannot open broken.toml.')).toContainText('line 2');
	await page.getByRole('button', { name: 'More' }).click();
	await page.keyboard.press('Escape');
	await expect(page.getByRole('button', { name: 'Open plan file' })).toBeHidden();
});

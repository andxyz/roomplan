export const noAnswer = 'The Roomplan server gives no answer. Is it still running?';

export async function post<T>(path: string, body: unknown): Promise<T> {
	let response: Response;
	try {
		response = await fetch(path, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(body)
		});
	} catch {
		throw new Error(noAnswer);
	}
	if (response.ok) return (await response.json()) as T;
	if (response.status === 422) throw new Error(((await response.json()) as { lines: string[] }).lines.join('\n'));
	throw new Error(`The Roomplan server has an error (${response.status}).`);
}

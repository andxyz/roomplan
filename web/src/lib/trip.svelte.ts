import type { Action, Outcome } from './rooms.ts';
import { readHotels, readStudents, readText } from './roster.ts';
import { post } from './api.ts';
import { findProblems, type Step } from './problems.ts';
import { cleanName, fileName, nameKey, newPlan, newSeed, plural, toTOML, type Plan } from './plan.ts';

const storageKey = 'roomplan';

type Place = Step | 'file';

type Note = { place: Place; text: string; bad?: boolean; before?: Plan; after: string };

export class Trip {
	plan = $state<Plan>(newPlan());
	#note = $state.raw<Note | null>(null);
	// An edit after the note makes it old. Undo would then also remove that edit.
	note = $derived(this.#note?.after === JSON.stringify(this.plan) ? this.#note : null);

	problems = $derived(findProblems(this.plan));

	// The text of the plan file, and the text of the file that the teacher has.
	file = $derived(toTOML({ ...this.plan, draft: this.problems.length > 0 }));
	#downloaded = $state<string | null>(null);
	downloaded = $derived(this.file === this.#downloaded);
	// The rooms of the server for exactly this file, or its message.
	#solved = $state.raw<{ file: string; outcome: Outcome } | null>(null);
	outcome = $derived(this.#solved?.file === this.file ? this.#solved.outcome : null);
	#failure = $state.raw<{ file: string; text: string; action: Action } | null>(null);
	failure = $derived(this.#failure?.file === this.file ? this.#failure : null);
	busy = $state(false);
	#empty = $derived(!this.plan.name && !this.plan.students.length && !this.plan.hotels.length);

	constructor() {
		const copy = sessionStorage.getItem(storageKey); // a phone can reload a tab in the background
		if (!copy) return;
		const { plan, downloaded } = JSON.parse(copy) as { plan: Plan; downloaded: string | null };
		this.plan = plan;
		this.#downloaded = downloaded;
	}

	store() {
		sessionStorage.setItem(storageKey, JSON.stringify({ plan: this.plan, downloaded: this.#downloaded }));
	}

	download() {
		const link = document.createElement('a');
		link.href = URL.createObjectURL(new Blob([this.file], { type: 'application/toml' }));
		link.download = fileName(this.plan);
		link.click();
		setTimeout(() => URL.revokeObjectURL(link.href), 60_000); // Safari reads the file after the click
		this.#downloaded = this.file;
	}

	async open(file: File): Promise<boolean> {
		try {
			const { plan, problems } = await post<{ plan: Plan; problems: string[] }>('/api/read', {
				text: await file.text()
			});
			if (plan.schema !== 1) throw new Error(problems[0]);
			if (!this.mayReplace()) return false;
			delete plan.draft; // the app decides this from the problems
			if (!/^[a-z0-9]{6}$/.test(plan.seed)) plan.seed = newSeed(); // no step has a field for the seed
			this.plan = plan;
			this.#downloaded = this.file;
			return true;
		} catch (error) {
			this.#fail('file', `Roomplan cannot open ${file.name}.\n${(error as Error).message}`);
			return false;
		}
	}

	startNew(students: string[] = []): boolean {
		if (!this.mayReplace()) return false;
		this.plan = { ...newPlan(), students: [...students] };
		this.#downloaded = null;
		return true;
	}

	mayReplace(): boolean {
		return this.#empty || this.downloaded || confirm('This trip has changes that are not in a plan file. Lose them?');
	}

	async solve(action: Action) {
		if (this.busy) return; // a second tap
		const sent = this.file;
		this.busy = true;
		this.#failure = null;
		try {
			const outcome = await post<Outcome>('/api/rooms', { plan: this.plan, action });
			if (this.file !== sent) {
				this.#solved = null; // the trip changed in between, so the Rooms step asks again
				return;
			}
			this.plan.seed = outcome.seed;
			for (const [i, hotel] of outcome.hotels.entries()) {
				this.plan.hotels[i].outcome = hotel.rooms.map((room) => room.students);
			}
			if (outcome.saved) this.plan.saved_as = { month: this.plan.month, name: cleanName(this.plan.name) };
			this.#solved = { file: this.file, outcome };
		} catch (error) {
			this.#failure = { file: sent, text: (error as Error).message, action };
		} finally {
			this.busy = false;
		}
	}

	addStudents(names: string[], from = '') {
		names = names.map(cleanName).filter(Boolean);
		const text = `Added ${plural(names.length, 'name')}${from}.`;
		this.#change('students', text, () => this.plan.students.push(...names));
	}

	importStudents(file: File) {
		return this.#import('students', file, (text) => {
			this.addStudents(readStudents(text, file.name), ` from ${file.name}`);
		});
	}

	pasteStudents(text: string): boolean {
		const lines = text.split(/\r?\n/).filter((line) => line.trim());
		if (lines.length < 2) return false; // the input takes one name as it is
		this.addStudents(nameKey(lines[0]) === 'name' ? lines.slice(1) : lines);
		return true;
	}

	removeStudents() {
		const count = plural(this.plan.students.length, 'student');
		this.#change('students', `Removed ${count}.`, () => (this.plan.students = []));
	}

	addHotel() {
		this.plan.hotels.push({ name: '', rooms: [{ size: 2, count: 1 }] });
	}

	moveHotel(from: number, to: number) {
		this.plan.hotels.splice(to, 0, ...this.plan.hotels.splice(from, 1));
	}

	removeHotel(i: number) {
		this.#change('hotels', `Removed ${this.hotelName(i)}.`, () => this.plan.hotels.splice(i, 1));
	}

	hotelName(i: number): string {
		return cleanName(this.plan.hotels[i].name) || `hotel ${i + 1}`;
	}

	// The stays that are over are always the first hotels.
	#markStays(i: number, over: boolean) {
		for (const [j, hotel] of this.plan.hotels.entries()) {
			if (over ? j <= i : j >= i) hotel.stayed = over || undefined;
		}
	}

	setStayed(i: number, over: boolean) {
		const outcome = this.outcome;
		this.#markStays(i, over);
		if (this.problems.length) return;
		if (outcome) this.#solved = { file: this.file, outcome }; // the rooms stay on the screen until the answer
		void this.solve('show');
	}

	reopenHotel(i: number) {
		this.#change('hotels', `You can change ${this.hotelName(i)} again.`, () => this.#markStays(i, false));
	}

	importHotels(file: File) {
		return this.#import('hotels', file, (text) => {
			const hotels = readHotels(text);
			const note = `Added ${plural(hotels.length, 'hotel')} from ${file.name}.`;
			this.#change('hotels', note, () => this.plan.hotels.push(...hotels));
		});
	}

	async #import(place: Place, file: File, use: (text: string) => void) {
		try {
			use(readText(await file.arrayBuffer()));
		} catch (error) {
			this.#fail(place, (error as Error).message);
		}
	}

	#fail(place: Place, text: string) {
		this.#note = { place, text, bad: true, after: JSON.stringify(this.plan) };
	}

	#change(place: Place, text: string, edit: () => void) {
		const before = $state.snapshot(this.plan);
		edit();
		this.#note = { place, text, before, after: JSON.stringify(this.plan) };
	}

	undo() {
		if (this.note?.before) this.plan = this.note.before;
		this.#note = null;
	}

	dismiss() {
		this.#note = null;
		this.#solved = null; // another trip can change the history store before the next look at the rooms
	}
}

export const trip = new Trip();

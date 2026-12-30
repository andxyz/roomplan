import { readHotels, readStudents, readText } from './roster.ts';
import { findProblems, type Step } from './problems.ts';
import { cleanName, nameKey, newPlan, plural, type Plan } from './plan.ts';

const storageKey = 'roomplan';

type Note = { step: Step; text: string; bad?: boolean; before?: Plan; after: string };

export class Trip {
	plan = $state<Plan>(newPlan());
	#note = $state.raw<Note | null>(null);
	// An edit after the note makes it old. Undo would then also remove that edit.
	note = $derived(this.#note?.after === JSON.stringify(this.plan) ? this.#note : null);

	problems = $derived(findProblems(this.plan));

	constructor() {
		const copy = sessionStorage.getItem(storageKey); // a phone can reload a tab in the background
		if (copy) this.plan = (JSON.parse(copy) as { plan: Plan }).plan;
	}

	store() {
		sessionStorage.setItem(storageKey, JSON.stringify({ plan: this.plan }));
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

	importHotels(file: File) {
		return this.#import('hotels', file, (text) => {
			const hotels = readHotels(text);
			const note = `Added ${plural(hotels.length, 'hotel')} from ${file.name}.`;
			this.#change('hotels', note, () => this.plan.hotels.push(...hotels));
		});
	}

	async #import(step: Step, file: File, use: (text: string) => void) {
		try {
			use(readText(await file.arrayBuffer()));
		} catch (error) {
			this.#note = { step, text: (error as Error).message, bad: true, after: JSON.stringify(this.plan) };
		}
	}

	#change(step: Step, text: string, edit: () => void) {
		const before = $state.snapshot(this.plan);
		edit();
		this.#note = { step, text, before, after: JSON.stringify(this.plan) };
	}

	undo() {
		if (this.note?.before) this.plan = this.note.before;
		this.dismiss();
	}

	dismiss() {
		this.#note = null;
	}
}

export const trip = new Trip();

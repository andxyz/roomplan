import { bedsIn, cleanName, hasOutcome, nameKey, plural, type Plan } from './plan.ts';

export type Step = 'trip' | 'students' | 'hotels';

export type Problem = {
	step: Step;
	text: string;
	waiting?: boolean; // the step has no entry yet, so the step itself does not show the problem
};

// Finds a problem exactly when plan.Validate in Go finds one. The texts say what to do.
export function findProblems(plan: Plan): Problem[] {
	const problems: Problem[] = [];
	const add = (step: Step, text: string, waiting = false) => problems.push({ step, text, waiting });

	if (!cleanName(plan.name)) add('trip', 'Give the trip a name.');
	const [year, month] = plan.month.split('-');
	if (!/^\d{4}$/.test(year)) add('trip', 'Enter the year as four digits.');
	if (!/^(0[1-9]|1[0-2])$/.test(month)) add('trip', 'Choose the month.');

	if (!plan.students.length) add('students', 'Add at least one student.', true);
	const groups = new Map<string, string[]>();
	for (const [i, name] of plan.students.entries()) {
		const key = nameKey(name);
		if (key) groups.set(key, [...(groups.get(key) ?? []), cleanName(name)]);
		else add('students', `Student ${i + 1} has no name.`);
	}
	for (const [name, ...others] of groups.values()) {
		if (!others.length) continue;
		const times = others.length === 1 ? 'twice' : `${others.length + 1} times`;
		const advice = 'Remove the extra, or add a last name if they are different students.';
		add('students', `${name} is in the list ${times}. ${advice}`);
	}

	if (!plan.hotels.length) add('hotels', 'Add at least one hotel.', true);
	const names = plan.hotels.map((hotel) => cleanName(hotel.name));
	for (const [i, hotel] of plan.hotels.entries()) {
		const name = names[i] || `Hotel ${i + 1}`;
		if (!names[i]) add('hotels', `Hotel ${i + 1} needs a name.`);
		else if (names.indexOf(names[i]) === i && names.lastIndexOf(names[i]) !== i) {
			add('hotels', `${name} is listed more than once. Give each stay its own name.`);
		}
		if (hotel.rooms.some(({ size, count }) => size < 1 || count < 1)) {
			add('hotels', `${name} has a room size with a 0 in it. Fill it in or remove it.`);
		}
		const short = plan.students.length - bedsIn(hotel);
		if (hotel.stayed) {
			if (!hasOutcome(hotel)) add('hotels', `${name} is a finished stay, but its students do not fit its rooms.`);
			if (i > 0 && !plan.hotels[i - 1].stayed) {
				add('hotels', `${name} is a finished stay, but the hotel before it is not.`);
			}
		} else if (short > 0) add('hotels', `${name} needs ${plural(short, 'more bed')}.`);
	}
	return problems;
}

import { newPlan, type Plan } from './plan.ts';

const storageKey = 'roomplan';

export class Trip {
	plan = $state<Plan>(newPlan());

	constructor() {
		const copy = sessionStorage.getItem(storageKey); // a phone can reload a tab in the background
		if (copy) this.plan = (JSON.parse(copy) as { plan: Plan }).plan;
	}

	store() {
		sessionStorage.setItem(storageKey, JSON.stringify({ plan: this.plan }));
	}
}

export const trip = new Trip();

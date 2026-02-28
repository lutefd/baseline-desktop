import { writable } from 'svelte/store';

export type Route = 'settings' | 'dashboard' | 'trends' | 'correlations' | 'opponents' | 'opponent-detail';

const defaultRoute: Route = 'dashboard';

function fromHash(): Route {
  const value = window.location.hash.replace('#', '') as Route;
  const valid: Route[] = ['settings', 'dashboard', 'trends', 'correlations', 'opponents', 'opponent-detail'];
  return valid.includes(value) ? value : defaultRoute;
}

export const route = writable<Route>(typeof window !== 'undefined' ? fromHash() : defaultRoute);

export function navigate(next: Route) {
  window.location.hash = next;
  route.set(next);
}

if (typeof window !== 'undefined') {
  window.addEventListener('hashchange', () => route.set(fromHash()));
}

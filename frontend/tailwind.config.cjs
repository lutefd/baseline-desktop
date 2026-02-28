/** @type {import('tailwindcss').Config} */
module.exports = {
	content: ["./index.html", "./src/**/*.{svelte,ts}"],
	theme: {
		extend: {
			colors: {
				"bg-top": "var(--bg-top)",
				"bg-bottom": "var(--bg-bottom)",
				"text-primary": "var(--text-primary)",
				"text-secondary": "var(--text-secondary)",
				accent: "var(--accent)",
				"accent-soft": "var(--accent-soft)",
				"tennis-green": "var(--tennis-green)",
			},
			borderRadius: {
				card: "var(--radius-card)",
				pill: "var(--radius-pill)",
				badge: "var(--radius-badge)",
			},
			boxShadow: {
				card: "var(--shadow-card)",
			},
			fontFamily: {
				rounded: "var(--font-rounded)",
			},
		},
	},
	plugins: [],
};

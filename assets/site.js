// sush.us: the only script on the site. Everything works without it.
(() => {
	const root = document.documentElement;
	const dark = matchMedia("(prefers-color-scheme: dark)");
	const store = {
		get: () => { try { return localStorage.getItem("theme"); } catch { return null; } },
		set: (v) => { try { v ? localStorage.setItem("theme", v) : localStorage.removeItem("theme"); } catch {} },
	};

	// Theme: follow the OS unless the visitor chose otherwise.
	const saved = store.get();
	if (saved) root.dataset.theme = saved;

	addEventListener("DOMContentLoaded", () => {
		const button = document.getElementById("theme");
		button.hidden = false;
		button.addEventListener("click", () => {
			const system = dark.matches ? "dark" : "light";
			const next = (root.dataset.theme || system) === "dark" ? "light" : "dark";
			// Choosing what the OS already says means "follow the OS" again.
			if (next === system) delete root.dataset.theme;
			else root.dataset.theme = next;
			store.set(next === system ? null : next);
		});
	});

	// For those who open the console. Hello.
	const [a, b, c] = {
		401: ["Illegal operation.", "Gotcha.", "Error 401 - Careful, some jellyfish sting.."],
		403: ["Illegal operation.", "Gotcha.", "Error 403 - Careful, some jellyfish sting.."],
		404: ["*nervous laughter*", "Sorry.", "Error 404 - Jellyfish lost this link. Darn."],
		418: ["I'm a teapot.", "Really.", "Error 418 - The jellyfish is steeping. Try the cake instead."],
		500: ["*bubbles*", "Oops.", "Error 500 - Jellyfish tripped over a cable."],
	}[root.dataset.status] || ["Oh, hello.", "Curious one, eh?", "View source is nicer than you'd think. Or try: curl sush.us"];
	console.log(`%c
 |__
/  |\\  ${a}
|  o|
\\__|/            ${b}
/  |\\

${c}`, "font-family:monospace;color:#8f7bb3");
})();

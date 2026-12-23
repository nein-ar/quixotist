// the theme button, its key and the search key
(() => {
	const themes = ["nein.ar", "original-light", "new-light", "original-dark", "dark", "red-dark"];
	const root = document.documentElement;
	const button = document.getElementById("theme-button");
	const show = () => button.textContent = "◐ " + root.dataset.theme;
	const next = () => {
		root.dataset.theme = themes[(themes.indexOf(root.dataset.theme) + 1) % themes.length];
		try { localStorage.setItem("nein-theme", root.dataset.theme); } catch (e) {}
		show();
	};
	button.addEventListener("click", next);
	button.hidden = false;
	show();

	document.addEventListener("keydown", e => {
		if (e.ctrlKey || e.altKey || e.metaKey || /^(INPUT|SELECT|TEXTAREA)$/.test(document.activeElement.tagName)) return;
		if (e.key.toLowerCase() === "c") next();
		const search = e.key === "/" && document.querySelector('input[type="search"]');
		if (search) {
			e.preventDefault();
			search.focus();
		}
	});
})();

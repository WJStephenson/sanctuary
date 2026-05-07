<script lang="ts">
	import { page } from '$app/state';
	import favicon from '$lib/assets/favicon.svg';
	import '../app.css';

	let { children } = $props();

	function navCurrent(href: string) {
		const p = page.url.pathname;
		if (href === '/') return p === '/' ? 'page' : undefined;
		return p === href || p.startsWith(href + '/') ? 'page' : undefined;
	}
</script>

<svelte:head>
	<title>Sanctuary</title>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="app-shell">
	<header class="site-header">
		<div class="site-header__inner">
			<div class="site-brand">
				<h1 class="site-brand__title">
					<a href="/">Sanctuary</a>
				</h1>
				<p class="site-brand__tagline muted">Personal Git forge</p>
			</div>
			<nav class="site-nav" aria-label="Primary">
				<a href="/" aria-current={navCurrent('/')}>Home</a>
				<a href="/repos" aria-current={navCurrent('/repos')}>Repositories</a>
				<a href="/browse" aria-current={navCurrent('/browse')}>Browse</a>
				<a href="/graph" aria-current={navCurrent('/graph')}>Graph</a>
				<a href="/issues" aria-current={navCurrent('/issues')}>Issues</a>
				<a href="/pulls" aria-current={navCurrent('/pulls')}>Pull requests</a>
				<a href="/guard" aria-current={navCurrent('/guard')}>Guard</a>
				<a href="/search" aria-current={navCurrent('/search')}>Search</a>
				<a href="/timemachine" aria-current={navCurrent('/timemachine')}>Time machine</a>
				<a href="/wiki" aria-current={navCurrent('/wiki')}>Wiki</a>
			</nav>
		</div>
	</header>
	<main class="site-main">
		{@render children()}
	</main>
</div>

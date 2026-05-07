<script lang="ts">
	import * as api from '$lib/api';

	let q = $state('');
	let root = $state('');
	let matches = $state<{ path: string; line: number; text: string }[]>([]);
	let err = $state<string | null>(null);

	async function run() {
		err = null;
		try {
			const r = await api.searchCode(q, root || undefined);
			matches = r.matches;
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
			matches = [];
		}
	}
</script>

<svelte:head>
	<title>Search · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 class="section-title">Deep search</h2>
	<p class="muted" style="margin: 0;">
		Uses <strong>ripgrep</strong> (<span class="mono">rg</span>) on the server. Install it on the host for this to work.
	</p>
	<div class="row">
		<input type="text" bind:value={q} placeholder="Search pattern" />
		<input type="text" bind:value={root} placeholder="Root path (optional)" />
		<button type="button" onclick={run}>Search</button>
	</div>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	<ul class="content-list">
		{#each matches as m}
			<li>
				<span class="mono">{m.path}:{m.line}</span>
				<pre class="search-snippet">{m.text}</pre>
			</li>
		{/each}
	</ul>
</section>

<script lang="ts">
	import * as api from '$lib/api';

	let date = $state('');
	let snap = $state<unknown>(null);
	let err = $state<string | null>(null);

	async function load() {
		err = null;
		snap = null;
		try {
			const r = await api.timemachine(date);
			snap = r.snapshot;
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}
</script>

<svelte:head>
	<title>Time machine · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Time machine</h2>
	<p class="muted" style="margin: 0;">Commits that landed on a given UTC calendar day across indexed repositories.</p>
	<div class="row">
		<input type="date" bind:value={date} />
		<button type="button" onclick={load} disabled={!date}>Load</button>
	</div>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	{#if snap}
		<pre style="overflow: auto; font-size: 0.85rem;">{JSON.stringify(snap, null, 2)}</pre>
	{/if}
</section>

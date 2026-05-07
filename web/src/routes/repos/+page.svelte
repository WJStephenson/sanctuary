<script lang="ts">
	import { onMount } from 'svelte';
	import * as api from '$lib/api';

	let repos = $state<api.IndexedRepo[]>([]);
	let err = $state<string | null>(null);

	onMount(async () => {
		try {
			const r = await api.listRepositories();
			repos = r.repositories;
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	});

	async function refresh() {
		err = null;
		try {
			await api.reindex();
			const r = await api.listRepositories();
			repos = r.repositories;
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}
</script>

<svelte:head>
	<title>Repositories · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 class="section-title">Indexed repositories</h2>
	<p class="muted" style="margin: 0;">
		The indexer refreshes discovered Git folders automatically. Use Re-index now after changing paths outside Sanctuary.
	</p>
	<button type="button" onclick={refresh}>Re-index now</button>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	{#if repos.length === 0 && !err}
		<p class="muted">No repositories indexed yet. Scan from Home or create a managed repo.</p>
	{/if}
	{#if repos.length > 0}
		<table>
			<thead>
				<tr>
					<th>Name</th>
					<th>Path</th>
					<th></th>
				</tr>
			</thead>
			<tbody>
				{#each repos as r}
					<tr>
						<td>{r.name}{r.isManaged ? ' · managed' : ''}</td>
						<td class="mono">{r.path}</td>
						<td class="repo-links">
							<a href={`/repo?path=${encodeURIComponent(r.path)}`}>History</a>
							<span class="inline-sep">·</span>
							<a href={`/browse?path=${encodeURIComponent(r.path)}`}>Browse</a>
							<span class="inline-sep">·</span>
							<a href={`/graph?path=${encodeURIComponent(r.path)}`}>Graph</a>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}
</section>

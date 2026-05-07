<script lang="ts">
	import { page } from '$app/state';
	import { browser } from '$app/environment';
	import * as api from '$lib/api';

	let path = $derived(page.url.searchParams.get('path') ?? '');
	let commits = $state<api.GraphCommit[]>([]);
	let err = $state<string | null>(null);

	$effect(() => {
		if (!browser || !path) {
			commits = [];
			return;
		}
		api
			.browseGraph(path, 120)
			.then((r) => {
				commits = r.commits;
				err = null;
			})
			.catch((e) => {
				err = e instanceof Error ? e.message : String(e);
				commits = [];
			});
	});
</script>

<svelte:head>
	<title>Commit graph data · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Commit graph</h2>
	<p class="muted" style="margin: 0;">
		Each row lists a commit and its parent hashes. A richer visual graph can be layered on this data later.
	</p>
	{#if !path}
		<p class="muted">Add <span class="mono">?path=/absolute/repo</span> or use the Graph link on Repositories.</p>
	{:else if err}
		<p class="err">{err}</p>
	{:else}
		<p class="mono muted" style="margin: 0; word-break: break-all;">{path}</p>
		<div style="overflow-x: auto;">
			<table>
				<thead>
					<tr>
						<th>Commit</th>
						<th>Parents</th>
						<th>Message</th>
					</tr>
				</thead>
				<tbody>
					{#each commits as c}
						<tr>
							<td class="mono">{c.hash.slice(0, 7)}</td>
							<td class="mono" style="font-size: 0.85em;">
								{#each c.parents as p, i}
									{i > 0 ? ', ' : ''}{p.slice(0, 7)}
								{/each}
							</td>
							<td style="white-space: pre-wrap;">{c.message}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>

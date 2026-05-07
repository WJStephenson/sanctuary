<script lang="ts">
	import { page } from '$app/state';
	import { browser } from '$app/environment';
	import { getCommits, type CommitSummary } from '$lib/api';

	let commits = $state<CommitSummary[]>([]);
	let loading = $state(false);
	let errorText = $state<string | null>(null);

	const repoPath = $derived(page.url.searchParams.get('path'));

	$effect(() => {
		const p = repoPath;
		if (!browser) return;
		if (!p) {
			commits = [];
			errorText = 'No repository path given. Open History from the home page.';
			return;
		}
		loading = true;
		errorText = null;
		getCommits(p)
			.then((res) => {
				commits = res.commits;
			})
			.catch((e) => {
				errorText = e instanceof Error ? e.message : String(e);
				commits = [];
			})
			.finally(() => {
				loading = false;
			});
	});
</script>

<svelte:head>
	<title>Commit history · Sanctuary</title>
</svelte:head>

<section class="stack">
	<p style="margin: 0;"><a href="/" class="link-back">← Back</a></p>

	{#if repoPath}
		<div class="panel stack">
			<h2 class="section-title">Commit history</h2>
			<p class="mono muted code-path">{repoPath}</p>
		</div>
	{/if}

	{#if loading}
		<p class="muted">Loading…</p>
	{/if}

	{#if errorText}
		<p class="err" role="alert">{errorText}</p>
	{/if}

	{#if !loading && commits.length === 0 && !errorText && repoPath}
		<p class="muted">No commits yet.</p>
	{/if}

	{#if commits.length > 0}
		<div class="panel">
			<div class="table-wrap">
				<table>
					<thead>
						<tr>
							<th>Commit</th>
							<th>When</th>
							<th>Author</th>
							<th>Message</th>
						</tr>
					</thead>
					<tbody>
						{#each commits as c}
							<tr>
								<td class="mono">{c.hash.slice(0, 7)}</td>
								<td>{new Date(c.when).toLocaleString()}</td>
								<td>{c.author}</td>
								<td class="cell-pre">{c.message}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	{/if}
</section>

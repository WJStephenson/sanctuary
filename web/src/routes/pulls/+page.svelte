<script lang="ts">
	import { onMount } from 'svelte';
	import * as api from '$lib/api';

	let repos = $state<api.IndexedRepo[]>([]);
	let pulls = $state<api.PullRequest[]>([]);
	let repoId = $state(0);
	let title = $state('');
	let body = $state('');
	let sourceBranch = $state('');
	let targetBranch = $state('main');
	let err = $state<string | null>(null);

	onMount(async () => {
		try {
			const r = await api.listRepositories();
			repos = r.repositories;
			await load();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	});

	async function load() {
		const r = await api.listPulls(repoId || undefined);
		pulls = r.pullRequests;
	}

	async function submit() {
		err = null;
		if (!repoId || !title.trim()) return;
		try {
			await api.createPull(repoId, title.trim(), body, sourceBranch, targetBranch);
			title = '';
			body = '';
			sourceBranch = '';
			await load();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}
</script>

<svelte:head>
	<title>Pull requests · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Pull requests</h2>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	<label class="stack" style="gap: 0.2rem;">
		<span class="muted">Repository</span>
		<select bind:value={repoId} onchange={() => load()}>
			<option value={0}>All</option>
			{#each repos as r}
				<option value={r.id}>{r.name}</option>
			{/each}
		</select>
	</label>
	<div class="stack" style="gap: 0.5rem; margin-top: 0.5rem;">
		<input type="text" bind:value={title} placeholder="Title" />
		<textarea bind:value={body} placeholder="Description" rows={3} style="width: 100%; font: inherit;"></textarea>
		<div class="row">
			<input type="text" bind:value={sourceBranch} placeholder="Source branch" />
			<input type="text" bind:value={targetBranch} placeholder="Target branch" />
		</div>
		<button type="button" onclick={submit} disabled={!repoId}>Open pull request</button>
	</div>
	{#if pulls.length > 0}
		<ul style="margin: 0.5rem 0 0; padding-left: 1.25rem;">
			{#each pulls as p}
				<li style="margin: 0.35rem 0;">
					<strong>{p.title}</strong>
					<span class="muted">
						· #{p.repoId} · {p.status} · {p.sourceBranch} → {p.targetBranch}</span>
				</li>
			{/each}
		</ul>
	{/if}
</section>

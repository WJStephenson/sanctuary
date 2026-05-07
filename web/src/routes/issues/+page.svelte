<script lang="ts">
	import { onMount } from 'svelte';
	import * as api from '$lib/api';

	let repos = $state<api.IndexedRepo[]>([]);
	let issues = $state<api.Issue[]>([]);
	let repoId = $state(0);
	let title = $state('');
	let body = $state('');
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
		const r = await api.listIssues(repoId || undefined);
		issues = r.issues;
	}

	async function submit() {
		err = null;
		if (!repoId || !title.trim()) return;
		try {
			await api.createIssue(repoId, title.trim(), body);
			title = '';
			body = '';
			await load();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}
</script>

<svelte:head>
	<title>Issues · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Issues</h2>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	<div class="row">
		<label class="stack" style="gap: 0.2rem;">
			<span class="muted">Repository</span>
		<select bind:value={repoId} onchange={() => load()}>
			<option value={0}>All</option>
				{#each repos as r}
					<option value={r.id}>{r.name}</option>
				{/each}
			</select>
		</label>
	</div>
	<div class="stack" style="gap: 0.5rem; margin-top: 0.5rem;">
		<input type="text" bind:value={title} placeholder="Title" />
		<textarea bind:value={body} placeholder="Description" rows={4} style="width: 100%; font: inherit;"></textarea>
		<button type="button" onclick={submit} disabled={!repoId}>Create issue</button>
	</div>
	{#if issues.length > 0}
		<ul style="margin: 0.5rem 0 0; padding-left: 1.25rem;">
			{#each issues as i}
				<li style="margin: 0.35rem 0;">
					<strong>{i.title}</strong>
					<span class="muted"> · repo #{i.repoId} · {i.status}</span>
					{#if i.body}
						<p style="margin: 0.15rem 0 0; white-space: pre-wrap;">{i.body}</p>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>

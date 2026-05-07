<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		getSettings,
		putSettings,
		scanAdopted,
		initManagedRepo,
		type DiscoveredRepo
	} from '$lib/api';

	let adoptRoot = $state('');
	let savedRoot = $state('');
	let repos = $state<DiscoveredRepo[]>([]);
	let busy = $state(false);
	let message = $state<string | null>(null);
	let errorText = $state<string | null>(null);
	let newRepoName = $state('');

	onMount(() => {
		void loadSettings();
	});

	async function loadSettings() {
		try {
			const s = await getSettings();
			savedRoot = s.adoptRoot ?? '';
			if (!adoptRoot) adoptRoot = savedRoot;
		} catch (e) {
			errorText = e instanceof Error ? e.message : String(e);
		}
	}

	async function saveAdoptRoot() {
		errorText = null;
		message = null;
		busy = true;
		try {
			await putSettings(adoptRoot.trim());
			savedRoot = adoptRoot.trim();
			message = 'Adopt folder saved.';
		} catch (e) {
			errorText = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
	}

	async function scan() {
		errorText = null;
		message = null;
		busy = true;
		try {
			const root = adoptRoot.trim();
			const res = await scanAdopted(root || undefined);
			repos = res.repos;
			message = `Found ${repos.length} Git project${repos.length === 1 ? '' : 's'}.`;
		} catch (e) {
			errorText = e instanceof Error ? e.message : String(e);
			repos = [];
		} finally {
			busy = false;
		}
	}

	async function createManaged() {
		const name = newRepoName.trim();
		if (!name) return;
		errorText = null;
		message = null;
		busy = true;
		try {
			const res = await initManagedRepo(name);
			newRepoName = '';
			message = `Bare repository created at ${res.path}.`;
		} catch (e) {
			errorText = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
	}

	function openHistory(path: string) {
		goto(`/repo?path=${encodeURIComponent(path)}`);
	}
</script>

<section class="stack">
	<div class="panel stack">
		<h2 style="margin: 0; font-size: 1.15rem;">Adopted repositories</h2>
		<p class="muted" style="margin: 0;">
			Enter an absolute path on this machine to scan for Git worktrees and bare repositories. The path is stored in Sanctuary data so you can scan again without retyping it.
		</p>
		<div class="row">
			<label class="stack" style="flex: 1; min-width: 12rem; gap: 0.2rem;">
				<span class="muted">Adopt folder</span>
				<input type="text" bind:value={adoptRoot} placeholder="/home/you/projects" autocomplete="off" />
			</label>
		</div>
		<div class="row">
			<button type="button" class="secondary" onclick={saveAdoptRoot} disabled={busy}>Save</button>
			<button type="button" onclick={scan} disabled={busy}>Scan for Git projects</button>
			{#if savedRoot}
				<span class="muted">Saved: <span class="mono">{savedRoot}</span></span>
			{/if}
		</div>
	</div>

	<div class="panel stack">
		<h2 style="margin: 0; font-size: 1.15rem;">Managed bare repository</h2>
		<p class="muted" style="margin: 0;">
			Create a new bare repository under the backend data directory (see server <span class="mono">-data</span> flag).
		</p>
		<div class="row">
			<input type="text" bind:value={newRepoName} placeholder="repository name" autocomplete="off" />
			<button type="button" onclick={createManaged} disabled={busy || !newRepoName.trim()}>Initialise bare repo</button>
		</div>
	</div>

	{#if errorText}
		<p class="err" role="alert">{errorText}</p>
	{/if}
	{#if message}
		<p class="muted">{message}</p>
	{/if}

	{#if repos.length > 0}
		<div class="panel stack">
			<h2 style="margin: 0; font-size: 1.15rem;">Discovered projects</h2>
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
							<td>{r.name}{r.isBare ? ' (bare)' : ''}</td>
							<td class="mono">{r.path}</td>
							<td><button type="button" class="secondary" onclick={() => openHistory(r.path)}>History</button></td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>

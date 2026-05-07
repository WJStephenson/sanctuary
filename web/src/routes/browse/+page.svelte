<script lang="ts">
	import { page } from '$app/state';
	import { browser } from '$app/environment';
	import * as api from '$lib/api';

	let path = $derived(page.url.searchParams.get('path') ?? '');
	let ref = $derived(page.url.searchParams.get('ref') ?? 'HEAD');
	let sub = $derived(page.url.searchParams.get('subpath') ?? '');
	let entries = $state<api.TreeEntry[]>([]);
	let err = $state<string | null>(null);

	$effect(() => {
		if (!browser || !path) {
			entries = [];
			return;
		}
		api
			.browseTree(path, ref, sub)
			.then((r) => {
				entries = r.entries;
				err = null;
			})
			.catch((e) => {
				err = e instanceof Error ? e.message : String(e);
				entries = [];
			});
	});

	function enter(nextPath: string) {
		const u = new URL(window.location.href);
		u.searchParams.set('subpath', nextPath);
		window.location.href = u.toString();
	}

	function up() {
		const parts = sub.split('/').filter(Boolean);
		parts.pop();
		const u = new URL(window.location.href);
		u.searchParams.set('subpath', parts.join('/'));
		window.location.href = u.toString();
	}
</script>

<svelte:head>
	<title>Browse · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">File browser</h2>
	{#if !path}
		<p class="muted">Add <span class="mono">?path=/absolute/repo</span> or open Browse from Repositories.</p>
	{:else}
		<p class="mono muted" style="margin: 0; word-break: break-all;">{path} @ {ref}{sub ? '/' + sub : ''}</p>
		<div class="row">
			{#if sub}
				<button type="button" class="secondary" onclick={up}>Up</button>
			{/if}
		</div>
		{#if err}
			<p class="err">{err}</p>
		{/if}
		<ul style="margin: 0; padding-left: 1.25rem;">
			{#each entries as e}
				<li style="margin: 0.25rem 0;">
					{#if e.type === 'tree'}
						<button type="button" class="secondary" onclick={() => enter(e.path)}>{e.name}/</button>
					{:else}
						<a href={api.blobUrl(path, ref, e.path)} target="_blank" rel="noreferrer">{e.name}</a>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>

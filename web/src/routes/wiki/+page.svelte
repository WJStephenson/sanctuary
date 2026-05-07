<script lang="ts">
	import { onMount } from 'svelte';
	import * as api from '$lib/api';

	let pages = $state<string[]>([]);
	let slug = $state('home');
	let markdown = $state('');
	let err = $state<string | null>(null);

	async function loadList() {
		const r = await api.listWiki();
		pages = r.pages;
	}

	async function loadPage() {
		err = null;
		try {
			const r = await api.getWikiPage(slug);
			markdown = r.markdown;
		} catch {
			markdown = '';
			err = 'Page not found (create below).';
		}
	}

	async function save() {
		err = null;
		try {
			await api.putWikiPage(slug, markdown);
			await loadList();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}

	onMount(async () => {
		await loadList();
		await loadPage();
	});
</script>

<svelte:head>
	<title>Wiki · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Wiki</h2>
	<p class="muted" style="margin: 0;">Markdown pages stored under <span class="mono">data/wiki</span> on the server.</p>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	<div class="row">
		<label class="stack" style="gap: 0.2rem;">
			<span class="muted">Slug</span>
			<input type="text" bind:value={slug} onchange={() => loadPage()} />
		</label>
		<button type="button" class="secondary" onclick={() => loadPage()}>Load</button>
		<button type="button" onclick={() => save()}>Save</button>
	</div>
	<textarea bind:value={markdown} rows={16} style="width: 100%; font: inherit;"></textarea>
	{#if pages.length > 0}
		<p class="muted" style="margin: 0;">Pages: {pages.join(', ')}</p>
	{/if}
</section>

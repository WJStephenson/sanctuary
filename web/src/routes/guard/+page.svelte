<script lang="ts">
	import { onMount } from 'svelte';
	import * as api from '$lib/api';

	let providers = $state<api.StorageProvider[]>([]);
	let jobs = $state<{ id: number; status: string; objectKey?: string; errorMessage?: string }[]>([]);
	let err = $state<string | null>(null);
	let msg = $state<string | null>(null);

	let name = $state('');
	let endpoint = $state('');
	let bucket = $state('');
	let region = $state('');
	let accessKeyId = $state('');
	let secretAccessKey = $state('');
	let useSsl = $state(true);

	let backupProviderId = $state(0);
	let passphrase = $state('');

	async function refresh() {
		err = null;
		const [p, j] = await Promise.all([api.listProviders(), api.listJobs()]);
		providers = p.providers;
		jobs = j.jobs;
	}

	onMount(() => {
		refresh().catch((e) => (err = e instanceof Error ? e.message : String(e)));
	});

	async function addProvider() {
		err = null;
		msg = null;
		try {
			await api.createProvider({
				name,
				endpoint,
				bucket,
				region,
				accessKeyId,
				secretAccessKey,
				useSsl
			});
			msg = 'Provider saved.';
			name = '';
			endpoint = '';
			bucket = '';
			region = '';
			accessKeyId = '';
			secretAccessKey = '';
			await refresh();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}

	async function runBackup() {
		err = null;
		msg = null;
		try {
			await api.triggerBackup(backupProviderId, passphrase);
			msg = 'Backup queued.';
			passphrase = '';
			await refresh();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
		}
	}
</script>

<svelte:head>
	<title>Guard · Sanctuary</title>
</svelte:head>

<section class="panel stack">
	<h2 style="margin: 0; font-size: 1.15rem;">Guard · cloud mirror</h2>
	<p class="muted" style="margin: 0;">
		Configure an S3-compatible endpoint. Secrets at rest require <span class="mono">SANCTUARY_SECRET</span> or
		<span class="mono">SANCTUARY_MASTER_KEY</span> on the server. Backup encrypts a tarball of your data directory before upload.
	</p>
	{#if err}
		<p class="err">{err}</p>
	{/if}
	{#if msg}
		<p class="muted">{msg}</p>
	{/if}

	<h3 style="margin: 0; font-size: 1rem;">New provider</h3>
	<div class="stack" style="gap: 0.4rem;">
		<input type="text" bind:value={name} placeholder="Label" />
		<input type="text" bind:value={endpoint} placeholder="Endpoint (host:port)" />
		<input type="text" bind:value={bucket} placeholder="Bucket" />
		<input type="text" bind:value={region} placeholder="Region" />
		<input type="text" bind:value={accessKeyId} placeholder="Access key ID" />
		<input type="password" bind:value={secretAccessKey} placeholder="Secret access key" />
		<label class="row"><input type="checkbox" bind:checked={useSsl} /> Use TLS</label>
		<button type="button" onclick={addProvider}>Save provider</button>
	</div>

	<h3 style="margin: 0.75rem 0 0; font-size: 1rem;">Providers</h3>
	<ul style="margin: 0; padding-left: 1.25rem;">
		{#each providers as p}
			<li class="mono">{p.name} · {p.endpoint} / {p.bucket}</li>
		{/each}
	</ul>

	<h3 style="margin: 0.75rem 0 0; font-size: 1rem;">Backup</h3>
	<div class="row">
		<select bind:value={backupProviderId}>
			<option value={0}>Choose provider…</option>
			{#each providers as p}
				<option value={p.id}>{p.name}</option>
			{/each}
		</select>
		<input type="password" bind:value={passphrase} placeholder="Backup passphrase" />
		<button type="button" onclick={runBackup} disabled={!backupProviderId || !passphrase}>Queue backup</button>
	</div>

	<h3 style="margin: 0.75rem 0 0; font-size: 1rem;">Recent jobs</h3>
	<button type="button" class="secondary" onclick={() => refresh()}>Refresh jobs</button>
	<ul style="margin: 0; padding-left: 1.25rem;">
		{#each jobs as j}
			<li class="mono">
				#{j.id} · {j.status}
				{#if j.objectKey}· {j.objectKey}{/if}
				{#if j.errorMessage}<span class="err"> · {j.errorMessage}</span>{/if}
			</li>
		{/each}
	</ul>
</section>

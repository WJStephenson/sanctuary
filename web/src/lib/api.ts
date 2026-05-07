const api = (path: string) => `/api/v1${path}`;

export async function getSettings(): Promise<{ adoptRoot: string }> {
	const r = await fetch(api('/settings'));
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

export async function putSettings(adoptRoot: string): Promise<{ adoptRoot: string }> {
	const r = await fetch(api('/settings'), {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ adoptRoot })
	});
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

export type DiscoveredRepo = {
	path: string;
	name: string;
	isBare: boolean;
};

export async function scanAdopted(root?: string): Promise<{ repos: DiscoveredRepo[] }> {
	const r = await fetch(api('/adopt/scan'), {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(root ? { root } : {})
	});
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

export async function initManagedRepo(name: string): Promise<{ path: string }> {
	const r = await fetch(api('/repos/managed'), {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ name })
	});
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

export type CommitSummary = {
	hash: string;
	message: string;
	author: string;
	when: string;
};

export async function getCommits(repoPath: string, limit = 100): Promise<{ commits: CommitSummary[] }> {
	const q = new URLSearchParams({ path: repoPath, limit: String(limit) });
	const r = await fetch(`${api('/repos/commits')}?${q}`);
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

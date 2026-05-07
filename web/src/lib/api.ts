const api = (path: string) => `/api/v1${path}`;

async function j<T>(r: Response): Promise<T> {
	if (!r.ok) throw new Error(await r.text());
	return r.json();
}

export async function getSettings(): Promise<{ adoptRoot: string }> {
	return j(await fetch(api('/settings')));
}

export async function putSettings(adoptRoot: string): Promise<{ adoptRoot: string }> {
	return j(
		await fetch(api('/settings'), {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ adoptRoot })
		})
	);
}

export type DiscoveredRepo = {
	path: string;
	name: string;
	isBare: boolean;
};

export async function scanAdopted(root?: string): Promise<{ repos: DiscoveredRepo[] }> {
	return j(
		await fetch(api('/adopt/scan'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(root ? { root } : {})
		})
	);
}

export async function initManagedRepo(name: string): Promise<{ path: string }> {
	return j(
		await fetch(api('/repos/managed'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ name })
		})
	);
}

export type CommitSummary = {
	hash: string;
	message: string;
	author: string;
	when: string;
};

export async function getCommits(repoPath: string, limit = 100): Promise<{ commits: CommitSummary[] }> {
	const q = new URLSearchParams({ path: repoPath, limit: String(limit) });
	return j(await fetch(`${api('/repos/commits')}?${q}`));
}

export type IndexedRepo = {
	id: number;
	path: string;
	name: string;
	isManaged: boolean;
	headHash?: string;
};

export async function listRepositories(): Promise<{ repositories: IndexedRepo[] }> {
	return j(await fetch(api('/repositories')));
}

export async function reindex(): Promise<void> {
	const r = await fetch(api('/indexer/reindex'), { method: 'POST' });
	if (!r.ok) throw new Error(await r.text());
}

export type TreeEntry = { name: string; path: string; type: string; mode: string };

export async function browseTree(path: string, ref: string, subpath: string): Promise<{ entries: TreeEntry[] }> {
	const q = new URLSearchParams({ path, ref: ref || 'HEAD', subpath });
	return j(await fetch(`${api('/browse/tree')}?${q}`));
}

export function blobUrl(repoPath: string, ref: string, file: string): string {
	const q = new URLSearchParams({ path: repoPath, ref: ref || 'HEAD', file });
	return `${api('/browse/blob')}?${q}`;
}

export type GraphCommit = {
	hash: string;
	parents: string[];
	message: string;
	author: string;
	when: string;
};

export async function browseGraph(repoPath: string, limit = 200): Promise<{ commits: GraphCommit[] }> {
	const q = new URLSearchParams({ path: repoPath, limit: String(limit) });
	return j(await fetch(`${api('/browse/graph')}?${q}`));
}

export type Issue = {
	id: number;
	repoId: number;
	title: string;
	body: string;
	status: string;
	createdAt: string;
	updatedAt: string;
};

export async function listIssues(repoId?: number): Promise<{ issues: Issue[] }> {
	const q = new URLSearchParams();
	if (repoId) q.set('repoId', String(repoId));
	return j(await fetch(`${api('/issues')}?${q}`));
}

export async function createIssue(repoId: number, title: string, body: string): Promise<{ id: number }> {
	return j(
		await fetch(api('/issues'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ repoId, title, body })
		})
	);
}

export type PullRequest = {
	id: number;
	repoId: number;
	title: string;
	body: string;
	status: string;
	sourceBranch: string;
	targetBranch: string;
	createdAt: string;
	updatedAt: string;
};

export async function listPulls(repoId?: number): Promise<{ pullRequests: PullRequest[] }> {
	const q = new URLSearchParams();
	if (repoId) q.set('repoId', String(repoId));
	return j(await fetch(`${api('/pulls')}?${q}`));
}

export async function createPull(
	repoId: number,
	title: string,
	body: string,
	sourceBranch: string,
	targetBranch: string
): Promise<{ id: number }> {
	return j(
		await fetch(api('/pulls'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ repoId, title, body, sourceBranch, targetBranch })
		})
	);
}

export type StorageProvider = {
	id: number;
	name: string;
	providerType: string;
	endpoint: string;
	bucket: string;
	region: string;
	accessKeyId: string;
	useSsl: boolean;
};

export async function listProviders(): Promise<{ providers: StorageProvider[] }> {
	return j(await fetch(api('/guard/providers')));
}

export async function createProvider(p: {
	name: string;
	endpoint: string;
	bucket: string;
	region: string;
	accessKeyId: string;
	secretAccessKey: string;
	useSsl: boolean;
}): Promise<{ id: number }> {
	return j(
		await fetch(api('/guard/providers'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ ...p, providerType: 's3' })
		})
	);
}

export async function listJobs(): Promise<{
	jobs: {
		id: number;
		status: string;
		objectKey?: string;
		errorMessage?: string;
	}[];
}> {
	return j(await fetch(api('/guard/jobs')));
}

export async function triggerBackup(providerId: number, passphrase: string): Promise<{ jobId: number }> {
	return j(
		await fetch(api('/guard/backup'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ providerId, passphrase })
		})
	);
}

export async function searchCode(q: string, root?: string): Promise<{ matches: { path: string; line: number; text: string }[] }> {
	const p = new URLSearchParams({ q });
	if (root) p.set('root', root);
	return j(await fetch(`${api('/search')}?${p}`));
}

export async function timemachine(date: string): Promise<{ snapshot: unknown }> {
	return j(await fetch(`${api('/timemachine')}?${new URLSearchParams({ date })}`));
}

export async function listWiki(): Promise<{ pages: string[] }> {
	return j(await fetch(api('/wiki')));
}

export async function getWikiPage(slug: string): Promise<{ slug: string; markdown: string }> {
	return j(await fetch(`${api('/wiki')}/${encodeURIComponent(slug)}`));
}

export async function putWikiPage(slug: string, markdown: string): Promise<void> {
	const r = await fetch(`${api('/wiki')}/${encodeURIComponent(slug)}`, {
		method: 'PUT',
		headers: { 'Content-Type': 'text/plain; charset=utf-8' },
		body: markdown
	});
	if (!r.ok) throw new Error(await r.text());
}

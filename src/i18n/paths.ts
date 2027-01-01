/** Keep both language switches and hreflang links on the same page. */
export function localePairPaths(pathname: string) {
	const path = pathname.replace(/\/$/, '') || '/';
	const en = path.replace(/^\/uz(?=\/|$)/, '') || '/';
	return { en, uz: en === '/' ? '/uz' : `/uz${en}` };
}

export function localePairUrls(site: URL, pathname: string) {
	const paths = localePairPaths(pathname);
	return {
		en: new URL(paths.en, site).href,
		uz: new URL(paths.uz, site).href,
	};
}

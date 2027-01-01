export interface Partner {
	/** Organisation name — also the logo's alt text. */
	name: string;
	/** Path under /public, e.g. '/partners/acme.png'. SVG or transparent PNG. */
	logo: string;
	/** Optional link to the partner's site. */
	href?: string;
	/**
	 * Tile background. Logos are drawn in full colour on a white tile by default.
	 * Set a dark value for logos whose wordmark is white (they would otherwise be
	 * invisible), or match the colour a logo already carries so the artwork blends
	 * into the tile instead of sitting on a visible square.
	 */
	background?: string;
	/**
	 * True when the logo artwork fills its whole canvas (a coloured square, a
	 * photo-like export). The image then covers the tile edge to edge instead of
	 * floating inside the usual padding.
	 */
	bleed?: boolean;
	/**
	 * Optical size nudge, `1` being the tile's natural fit. Logos exported on a
	 * roomy canvas read smaller than wordmarks that run edge to edge; scale those
	 * up a little so the row looks evenly weighted.
	 */
	scale?: number;
}

/**
 * Partner logos shown in the "Partners" section.
 *
 * To add one:
 *   1. Drop the file in `public/partners/` — SVG preferred, otherwise a PNG with
 *      a transparent background, ~400px wide.
 *   2. Add an entry below, with `background` / `bleed` if the artwork needs it.
 *
 * The section hides itself entirely while this list is empty.
 */
export const PARTNERS: Partner[] = [
	{
		name: 'Oriental Universiteti',
		href: 'https://orientaluniversity.uz',
		logo: '/partners/oriental-university.png',
		// White wordmark on a transparent canvas — needs a dark tile to be legible.
		background: '#15211c',
	},
	{
		name: 'Cambridge Unit School',
		href: 'https://cambridge-school.uz',
		logo: '/partners/cambridge-unit-school.png',
	},
	{
		name: 'Karshi International University',
		href: 'https://kiu.uz/en/main/',
		// Official mark from kiu.uz. Swap in the full horizontal lockup (mark +
		// wordmark) if the university supplies it.
		logo: '/partners/karshi-international-university.png',
	},
	{
		name: 'Salam International School',
		href: 'https://salamschool.uz',
		logo: '/partners/salam-international-school.jpg',
		// Artwork is a blue gradient square with no transparency; let it fill the
		// tile rather than float as a coloured block inside it.
		background: '#123a8c',
		bleed: true,
	},
	{
		name: "Yakubov's School",
		href: 'https://yakubovs.uz/en/',
		// Cropped to the wordmark; the source export sat on a large white canvas
		// that would have rendered the logo a third the size of its neighbours.
		logo: '/partners/yakubovs-school.png',
	},
	{
		name: 'The British School of Tashkent',
		href: 'https://www.nordangliaeducation.com/bst-tashkent',
		// Cropped to the lockup; the source sat on a square canvas with deep
		// top and bottom margins.
		logo: '/partners/british-school-of-tashkent.png',
	},
	{
		name: 'Zamin Maktabi',
		href: 'https://www.zaminmaktabi.uz',
		logo: '/partners/zamin-maktabi.png',
		// Round seal: at the default height its lettering is too small to read.
		scale: 1.35,
	},
	{
		name: 'Turon Odob-Ilm',
		href: 'https://www.turonodob-ilm.uz',
		logo: '/partners/turon-odob-ilm.png',
		scale: 1.3,
	},
	{
		name: 'Gorizont Modern School',
		href: 'https://gorizont-school.uz',
		logo: '/partners/gorizont-modern-school.png',
		// White wordmark; the tile carries the logo's own blue.
		background: '#013aa2',
		scale: 1.3,
	},
	{
		name: 'English Life',
		href: 'https://englishlifeschool.uz',
		logo: '/partners/english-life.png',
		// The mark sits on this blue gradient in the school's own artwork.
		background: 'linear-gradient(30deg, #003169, #1448a0 55%, #2065c0)',
		scale: 1.2,
	},
	{
		name: 'Karakul International School',
		href: 'https://kiuschool.uz',
		logo: '/partners/karakul-international-school.png',
		scale: 1.35,
	},
	{
		name: 'STEM School',
		href: 'https://stemschool.uz',
		// From the school's Telegram channel; the copy on its site is smaller and
		// misspells "Innovation".
		logo: '/partners/stem-school.png',
		scale: 1.35,
	},
];

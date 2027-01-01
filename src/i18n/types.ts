export type Locale = 'en' | 'uz';

export interface Messages {
	lang: Locale;
	ogLocale: string;
	metaTitle: string;
	metaDescription: string;
	brandShort: string;
	brandLegal: string;
	nav: {
		how: string;
		services: string;
		partners: string;
		pricing: string;
		faq: string;
		contact: string;
		switchToEn: string;
		switchToUz: string;
		menuOpen: string;
		menuClose: string;
		sections: string;
	};
	hero: {
		title: string[];
		subtitle: string;
	};
	contact: {
		cta: string;
		emailSubject: string;
		emailBody: string;
		whatsappPrefill: string;
	};
	how: {
		heading: string;
		intro: string;
		items: Array<{ title: string; body: string }>;
	};
	services: {
		heading: string;
		items: Array<{ title: string; body: string; art: 'globe' | 'books' | 'bell' | 'diploma' }>;
	};
	partners: {
		heading: string;
		newTab: string;
	};
	stats: {
		heading: string;
		institutions: string;
		regions: string;
		centres: string;
	};
	engagement: {
		heading: string;
		intro: string;
		items: Array<{ title: string; price: string; body: string }>;
	};
	faq: {
		heading: string;
		items: Array<{ question: string; answer: string }>;
	};
	footer: {
		whatsapp: string;
		telegram: string;
		privacy: string;
		rights: string;
		addressLabel: string;
		address: string;
		directions: string;
		contactLabel: string;
		pagesLabel: string;
	};
	privacy: {
		title: string;
		body: string;
		back: string;
	};
}

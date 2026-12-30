module.exports = {
  title: 'Go Notes',
  tagline: 'Сервис заметок и учебный CI/CD',
  url: 'https://yamazakk1.github.io',
  baseUrl: '/osa-cicd-practice/',
  trailingSlash: true,
  onBrokenLinks: 'throw',
  i18n: { defaultLocale: 'ru', locales: ['ru'] },
  presets: [
    ['classic', {
      docs: {
        routeBasePath: '/',
        sidebarPath: require.resolve('./sidebars.js'),
      },
      blog: false,
    }],
  ],
  themeConfig: {
    navbar: {
      title: 'Go Notes',
      items: [
        { type: 'docSidebar', sidebarId: 'docs', label: 'Документация', position: 'left' },
        { href: 'https://github.com/yamazakk1/osa-cicd-practice/releases', label: 'Релизы', position: 'right' },
      ],
    },
  },
};

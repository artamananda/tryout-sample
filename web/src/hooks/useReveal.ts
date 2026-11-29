import { useEffect } from 'react';

/**
 * Fades in elements marked with `data-reveal` as they scroll into view. The
 * hidden state only applies while this hook runs (html.lp-reveal), so content
 * is always visible without JavaScript and to crawlers.
 */
export default function useReveal(ready: boolean) {
  useEffect(() => {
    if (!ready || typeof IntersectionObserver === 'undefined') return;
    const root = document.documentElement;
    root.classList.add('lp-reveal');

    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-visible');
            observer.unobserve(entry.target);
          }
        });
      },
      { rootMargin: '0px 0px -8% 0px', threshold: 0.08 }
    );
    const observe = () =>
      document.querySelectorAll('[data-reveal]:not(.is-visible)').forEach((el) => observer.observe(el));
    observe();
    // Sections that render later (data from the API) are picked up too.
    const mutations = new MutationObserver(observe);
    mutations.observe(document.body, { childList: true, subtree: true });

    return () => {
      observer.disconnect();
      mutations.disconnect();
      root.classList.remove('lp-reveal');
    };
  }, [ready]);
}

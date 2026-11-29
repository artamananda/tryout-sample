import { useEffect, useState } from 'react';
import { loadLandingTestimonials } from '../../api/testimonial';
import TestimonialCard, { type TestimonialItem } from './TestimonialCard';

/** Cards shown before "Lihat semua"; the rest stay one click away. */
const INITIAL_COUNT = 9;
const SKELETON_COUNT = 6;

/**
 * Testimonials managed in the CMS. While loading, placeholder cards keep the
 * layout steady; with none published (or if the API fails) the whole section
 * is left out.
 */
export const Testimonials = () => {
  const [items, setItems] = useState<TestimonialItem[]>();
  const [expanded, setExpanded] = useState(false);

  useEffect(() => {
    let active = true;
    loadLandingTestimonials().then((results) => {
      if (!active) return;
      setItems(
        results.map((item) => ({
          key: item.testimonial_id,
          name: item.name,
          subtext: item.subtext,
          message: item.message,
          photo: item.display_photo_url,
          badges: item.badges
        }))
      );
    });
    return () => {
      active = false;
    };
  }, []);

  if (items && !items.length) return null;

  const collapsible = !!items && items.length > INITIAL_COUNT;
  const visible =
    items && collapsible && !expanded ? items.slice(0, INITIAL_COUNT) : items;

  return (
    <div id="testimonials">
      <div className="container">
        <div className="section-title text-center">
          <h2>Testimoni</h2>
          <p>Cerita mereka yang sudah belajar bersama kami.</p>
        </div>
        <div
          className={`tm-wall-wrap${collapsible && !expanded ? ' is-collapsed' : ''}`}
        >
          <div className="tm-wall" aria-busy={!items}>
            {visible
              ? visible.map(({ key, ...item }) => (
                  <TestimonialCard key={key} {...item} />
                ))
              : Array.from({ length: SKELETON_COUNT }, (_, index) => (
                  <div
                    key={index}
                    className="tm-card tm-skeleton"
                    aria-hidden="true"
                  >
                    <span className="tm-skeleton-line" />
                    <span className="tm-skeleton-line" />
                    <span className="tm-skeleton-line is-short" />
                    <div className="tm-person">
                      <span className="tm-skeleton-avatar" />
                      <span className="tm-skeleton-line is-name" />
                    </div>
                  </div>
                ))}
          </div>
        </div>
        {collapsible && items && (
          <div className="tm-more">
            <button
              type="button"
              onClick={() => setExpanded((value) => !value)}
              aria-expanded={expanded}
            >
              {expanded
                ? 'Tampilkan lebih sedikit'
                : `Lihat semua ${items.length} testimoni`}
            </button>
          </div>
        )}
      </div>
    </div>
  );
};

import { useEffect, useState } from 'react';
import { getPublicTestimonials } from '../../api/testimonial';
import TestimonialCard, { type TestimonialItem } from './TestimonialCard';

type StaticTestimonial = {
  img: string;
  text: string;
  name: string;
  subtext: string;
};

/** Cards shown before "Lihat semua"; the rest stay one click away. */
const INITIAL_COUNT = 9;

const fromStatic = (items: StaticTestimonial[] = []): TestimonialItem[] =>
  items.map((item, index) => ({
    key: `${item.name}-${index}`,
    name: item.name,
    subtext: item.subtext,
    message: item.text,
    photo:
      item.img.startsWith('/') || item.img.startsWith('http')
        ? item.img
        : '/' + item.img
  }));

/**
 * Testimonials from the API (managed in the CMS). Until the API answers, or if
 * it fails or has none, the bundled list is shown, so the section never
 * disappears.
 */
export const Testimonials = (props: { data: StaticTestimonial[] }) => {
  const [items, setItems] = useState<TestimonialItem[]>(() =>
    fromStatic(props.data)
  );
  const [expanded, setExpanded] = useState(false);

  useEffect(() => {
    let active = true;
    getPublicTestimonials()
      .then((results) => {
        if (!active || !results.length) return;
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
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  const collapsible = items.length > INITIAL_COUNT;
  const visible =
    collapsible && !expanded ? items.slice(0, INITIAL_COUNT) : items;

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
          <div className="tm-wall">
            {visible.map(({ key, ...item }) => (
              <TestimonialCard key={key} {...item} />
            ))}
          </div>
        </div>
        {collapsible && (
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

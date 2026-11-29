import GradientText from './GradientText';
import Typewriter from 'typewriter-effect';
import { loadGallery, type GalleryItem } from '../../api/landing';
import useLandingList from '../../hooks/useLandingList';
import './Header.css';

/** Decorative layer behind the hero: dot grid, glows, rings and sparkles. */
const HeroDecor = () => (
  <div className="hero-decor" aria-hidden="true">
    <div className="hero-decor-grid" />
    <div className="hero-decor-glow is-gold" />
    <div className="hero-decor-glow is-blue" />
    <div className="hero-decor-beam" />
    <svg className="hero-decor-rings" viewBox="0 0 600 600">
      <circle cx="300" cy="300" r="290" />
      <circle cx="300" cy="300" r="220" className="is-dashed" />
      <circle cx="300" cy="300" r="150" />
    </svg>
    {[
      ['8%', '18%', 'is-plus'],
      ['46%', '12%', 'is-dot'],
      ['4%', '62%', 'is-dot'],
      ['40%', '78%', 'is-plus'],
      ['92%', '20%', 'is-plus'],
      ['88%', '72%', 'is-dot']
    ].map(([left, top, kind], index) => (
      <span
        key={index}
        className={`hero-sparkle ${kind}`}
        style={{ left, top, animationDelay: `${index * 0.7}s` }}
      />
    ))}
  </div>
);

/** Rolling strip of activity photos along the bottom of the hero. */
const HeroGalleryStrip = ({ gallery }: { gallery: GalleryItem[] }) => {
  if (!gallery.length) return null;
  // Rendered twice so the strip loops without a gap.
  const loop = [...gallery, ...gallery];
  return (
    <div className="hero-strip" aria-label="Galeri kegiatan TELISIK">
      <div className="hero-strip-track">
        {loop.map((item, index) => (
          <figure
            className="hero-strip-item"
            key={index}
            aria-hidden={index >= gallery.length}
          >
            <img
              src={item.image_url}
              alt={index < gallery.length ? item.title : ''}
              loading="lazy"
            />
          </figure>
        ))}
      </div>
    </div>
  );
};

export const Header = (props: any) => {
  const gallery = useLandingList(loadGallery) || [];
  // Photos pinned around the model, one per corner.
  const floatingPhotos = [0, 2, 4, 6]
    .map((index) => gallery[index])
    .filter(Boolean);
  return (
    <header id="header" className="header">
      <HeroDecor />
      <div className="header-container">
        <div className="header-content">
          <div className="header-text">
            <span className="hero-eyebrow">
              <span className="hero-eyebrow-dot" /> Platform belajar SKD CPNS &
              UTBK
            </span>
            <GradientText>
              {props.data ? props.data.title : 'Loading'}
            </GradientText>
            <div
              style={{
                color: '#fff',
                marginTop: 10,
                marginBottom: 30,
                fontSize: 16
              }}
            >
              <Typewriter
                options={{
                  strings: [props.data ? props.data.paragraph : 'Loading'],
                  autoStart: true,
                  loop: true
                }}
              />
            </div>
            <div className="header-buttons">
              <a href="#about" className="btn btn-custom page-scroll">
                SELENGKAPNYA
              </a>
              <a href="/tryout" className="btn btn-custom page-scroll">
                TRYOUT ONLINE
              </a>
            </div>
            <div className="header-buttons">
              <div style={{ position: 'relative', display: 'inline-block' }}>
                <span
                  style={{
                    position: 'absolute',
                    top: -8,
                    right: -8,
                    background: '#ff3b3b',
                    color: '#fff',
                    fontSize: 9,
                    fontWeight: 800,
                    padding: '2px 7px',
                    borderRadius: 10,
                    letterSpacing: 0.5,
                    textTransform: 'uppercase',
                    zIndex: 1,
                    boxShadow: '0 2px 6px rgba(255,59,59,0.5)',
                    animation: 'badgePulse 1.5s ease-in-out infinite'
                  }}
                >
                  NEW
                </span>
                <a
                  href="/bank-soal/skd-cpns"
                  className="btn btn-custom page-scroll"
                >
                  BANK SOAL SKD CPNS
                </a>
              </div>
            </div>
          </div>

          <div className="header-image">
            <div className="hero-visual">
              <div className="hero-visual-halo" aria-hidden="true" />
              {floatingPhotos.map((item, index) => (
                <figure
                  key={item.gallery_id}
                  className={`hero-photo is-${index + 1}`}
                  aria-hidden="true"
                >
                  <img src={item.image_url} alt="" loading="lazy" />
                </figure>
              ))}
              <img
                src={'/img/model.png'}
                alt="Tutor TELISIK"
                className="responsive-img hero-model"
              />
              <div className="hero-chip" aria-hidden="true">
                <span className="hero-chip-icon">📸</span>
                <span>
                  <b>Kegiatan TELISIK</b>
                  <small>Tryout, seminar & berbagi</small>
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
      <HeroGalleryStrip gallery={gallery} />
    </header>
  );
};

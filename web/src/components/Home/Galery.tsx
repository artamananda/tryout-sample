import React from 'react';
import { Image } from 'antd';
import { loadGallery } from '../../api/landing';
import useLandingList from '../../hooks/useLandingList';

export const Gallery = () => {
  const items = useLandingList(loadGallery);
  // Managed in the CMS: with no photos the section is left out.
  if (items && !items.length) return null;

  return (
    <div id="portfolio" className="text-center">
      <div className="container">
        <div className="section-title">
          <h2>Galeri</h2>
          <p>Beberapa dokumentasi kegiatan yang kami lakukan. </p>
        </div>
        {items ? (
          <Image.PreviewGroup>
            <div className="lp-gallery">
              {items.map((d, i) => (
                <figure
                  key={d.gallery_id}
                  className={`lp-shot lp-shot-${i + 1}`}
                  data-reveal
                >
                  <Image
                    src={d.image_url}
                    alt={d.title}
                    preview={{
                      mask: (
                        <span className="lp-shot-zoom">
                          <i
                            className="fa fa-search-plus"
                            aria-hidden="true"
                          ></i>
                        </span>
                      )
                    }}
                  />
                  <figcaption>
                    <h4>{d.title}</h4>
                  </figcaption>
                </figure>
              ))}
            </div>
          </Image.PreviewGroup>
        ) : (
          <div className="lp-gallery" aria-busy="true">
            {Array.from({ length: 9 }, (_, i) => (
              <div key={i} className={`lp-shot lp-shot-${i + 1} lp-skeleton`} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

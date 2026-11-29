import React from 'react';

export const Services = (props: any) => {
  return (
    <div id="services">
      <div className="container">
        <div className="section-title text-center">
          <h2>Layanan Kami</h2>
          <p>
            Kami juga menyediakan beberapa layanan yang merupakan{' '}
            <span style={{ fontStyle: 'italic' }}>core value</span> dari
            Telisik.
          </p>
        </div>
        <div className="lp-bento">
          {props.data
            ? props.data.map((d: any, i: number) => (
                <div
                  key={`${d.name}-${i}`}
                  className={`lp-service lp-service-${i + 1}`}
                  data-reveal
                >
                  <span className="lp-service-icon" aria-hidden="true">
                    <i className={d.icon}></i>
                  </span>
                  <div className="service-desc">
                    <h3>{d.name}</h3>
                    <p>{d.text}</p>
                  </div>
                </div>
              ))
            : 'loading'}
        </div>
      </div>
    </div>
  );
};

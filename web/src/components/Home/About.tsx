import React from 'react';

export const About = (props: any) => {
  return (
    <div id="about">
      <div className="container">
        <div className="lp-about">
          <div className="lp-about-media" data-reveal>
            <img src="img/about.jpg" alt="" />
          </div>
          <div className="about-text" data-reveal>
            <h2>Tentang Kami</h2>
            <p>{props.data ? props.data.paragraph : 'loading...'}</p>
            <h3>Mengapa harus memilih kami?</h3>
            <ul className="lp-why">
              {props.data
                ? [...props.data.Why, ...props.data.Why2].map(
                    (d: any, i: number) => (
                      <li key={`${d}-${i}`}>
                        <i className="fa fa-check" aria-hidden="true"></i>
                        {d}
                      </li>
                    )
                  )
                : 'loading'}
            </ul>
          </div>
        </div>
      </div>
    </div>
  );
};

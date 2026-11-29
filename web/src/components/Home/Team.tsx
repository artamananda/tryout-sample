import React from 'react';
import { loadTeam } from '../../api/landing';
import useLandingList from '../../hooks/useLandingList';

export const Team = () => {
  const defaultImg = 'img/team/default.jpg';
  const members = useLandingList(loadTeam);
  // Managed in the CMS: with no members the section is left out.
  if (members && !members.length) return null;

  return (
    <div id="team" className="text-center">
      <div className="container">
        <div className="col-md-8 col-md-offset-2 section-title">
          <h2>TIM Telisik</h2>
          <p>
            Berikut adalah tim yang terlibat dalam pengembangan Telisik. Mereka
            adalah insan yang peduli terhadap kemajuan teknologi dan pendidikan
            di Indonesia. Dengan latar belakang yang beragam, mereka bersatu
            untuk menciptakan platform yang bermanfaat bagi masyarakat. Mari
            kita kenali mereka lebih dekat!
          </p>
        </div>
        <div className="lp-team" aria-busy={!members}>
          {members
            ? members.map((d) => (
                <div key={d.member_id} className="lp-member" data-reveal>
                  <div className="lp-member-photo">
                    <img
                      src={d.photo_url || defaultImg}
                      alt={d.name}
                      loading="lazy"
                      onError={(e) => {
                        e.currentTarget.src = defaultImg;
                      }}
                    />
                  </div>
                  <div className="caption">
                    <h4>{d.name}</h4>
                    <p className="lp-member-job">{d.job}</p>
                    <p className="lp-member-uni">{d.university}</p>
                  </div>
                </div>
              ))
            : Array.from({ length: 10 }, (_, i) => (
                <div key={i} className="lp-member" aria-hidden="true">
                  <div className="lp-member-photo lp-skeleton" />
                  <div className="caption">
                    <span className="lp-skeleton lp-skeleton-line" />
                    <span className="lp-skeleton lp-skeleton-line is-short" />
                  </div>
                </div>
              ))}
        </div>
      </div>
    </div>
  );
};

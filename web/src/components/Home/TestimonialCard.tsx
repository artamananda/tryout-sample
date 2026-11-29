import type { ReactNode } from 'react';
import UserName from '../kit/UserName';
import type { UserBadges } from '../../types/badge.type';
import './Testimonial.css';

export type TestimonialItem = {
  key: string;
  name: string;
  subtext: string;
  message: string;
  photo: string;
  badges?: UserBadges;
};

type Props = Omit<TestimonialItem, 'key'> & {
  /** Fetch badges by account instead of passing them. */
  userId?: string;
  className?: string;
  children?: ReactNode;
};

const QuoteMark = () => (
  <svg
    className="tm-quote-mark"
    viewBox="0 0 32 32"
    fill="currentColor"
    aria-hidden="true"
  >
    <path d="M13 7C7.5 8.6 4 13 4 18.6V25h9v-9H8.4c.4-3.3 2.4-5.6 5.6-6.6L13 7zm15 0c-5.5 1.6-9 6-9 11.6V25h9v-9h-4.6c.4-3.3 2.4-5.6 5.6-6.6L28 7z" />
  </svg>
);

/** One quote card, used on the landing page and the participant's page. */
const TestimonialCard = ({
  name,
  subtext,
  message,
  photo,
  badges,
  userId,
  className,
  children
}: Props) => (
  <figure className={`tm-card${className ? ` ${className}` : ''}`}>
    <QuoteMark />
    <blockquote className="tm-message">{message}</blockquote>
    <figcaption className="tm-person">
      <div className="tm-avatar">
        {photo ? (
          <img src={photo} alt={name} loading="lazy" />
        ) : (
          <span aria-hidden="true">
            {(name || '?').charAt(0).toUpperCase()}
          </span>
        )}
      </div>
      <div className="tm-identity">
        <div className="tm-name">
          {badges || userId ? (
            <UserName
              userId={userId}
              name={name}
              badges={badges}
              showPackage={false}
              strong={false}
            />
          ) : (
            name
          )}
        </div>
        {subtext && <p className="tm-subtext">{subtext}</p>}
      </div>
    </figcaption>
    {children}
  </figure>
);

export default TestimonialCard;

import { useEffect, useMemo, useState } from 'react';
import { Alert, Empty, Result, Segmented, Skeleton, Tag } from 'antd';
import { useParams } from 'react-router-dom';
import PageHeader from '../../components/kit/PageHeader';
import renderTextWithMath from '../../components/RenderTextWithMath';
import {
  getTutorReview,
  type TutorReview,
  type TutorReviewQuestion
} from '../../api/tutor';
import { getErrorMessage } from '../../helpers/errorMessage';
import { SKD_SUBTEST_NAMES } from '../../types/skd.type';
import './Tutor.css';

const SUBTEST_ORDER = ['twk', 'tiu', 'tkp'];
const LETTERS = ['A', 'B', 'C', 'D', 'E', 'F'];

type Sort = 'nomor' | 'tersulit';

const isTKP = (q: TutorReviewQuestion) => q.type?.toLowerCase() === 'tkp';

/** Share of participants who got it right (TWK/TIU/UTBK); undefined for TKP or no answers. */
function correctRate(
  q: TutorReviewQuestion,
  stats?: { answered: number; chosen: number[] }
) {
  if (!stats || !stats.answered || isTKP(q)) return undefined;
  const index = q.options.indexOf(q.correct_answer);
  return index < 0 ? undefined : stats.chosen[index] / stats.answered;
}

const pct = (n: number) => `${Math.round(n * 100)}%`;

/** A tryout's full discussion for a tutor, with how participants answered. */
const TutorReviewScreen = () => {
  const { id = '' } = useParams();
  const [review, setReview] = useState<TutorReview>();
  const [error, setError] = useState<string>();
  const [subtest, setSubtest] = useState<string>('');
  const [sort, setSort] = useState<Sort>('nomor');

  useEffect(() => {
    getTutorReview(id)
      .then((data) => {
        setReview(data);
        const present = data.questions.map((q) => q.type?.toLowerCase());
        setSubtest(
          SUBTEST_ORDER.find((code) => present.includes(code)) ||
            present[0] ||
            ''
        );
      })
      .catch((err) =>
        setError(getErrorMessage(err, 'Pembahasan tidak dapat dimuat'))
      );
  }, [id]);

  const subtests = useMemo(() => {
    const present = Array.from(
      new Set((review?.questions || []).map((q) => q.type?.toLowerCase()))
    );
    return [
      ...SUBTEST_ORDER.filter((c) => present.includes(c)),
      ...present.filter((c) => !SUBTEST_ORDER.includes(c))
    ];
  }, [review]);

  const visible = useMemo(() => {
    if (!review) return [];
    const list = review.questions
      .map((q, i) => ({ q, number: i + 1 }))
      .filter(({ q }) => q.type?.toLowerCase() === subtest);
    // Number within the subtest, as participants see it.
    const numbered = list.map((item, i) => ({ ...item, number: i + 1 }));
    if (sort === 'tersulit') {
      numbered.sort(
        (a, b) =>
          (correctRate(a.q, review.stats[a.q.question_id]) ?? 2) -
          (correctRate(b.q, review.stats[b.q.question_id]) ?? 2)
      );
    }
    return numbered;
  }, [review, subtest, sort]);

  const header = (
    <PageHeader
      title={review ? review.title : 'Pembahasan'}
      subtitle={
        review
          ? `${review.program_name || 'Tanpa program'} · ${review.participants} peserta mengerjakan`
          : undefined
      }
      back="/tutor"
      backLabel="Program Tutor"
    />
  );

  if (error) {
    return (
      <div className="tl-page tt-tutor">
        {header}
        <section className="tt-panel">
          <Result
            status="404"
            title={error}
            subTitle="Tryout ini tidak ada di program yang kamu pegang."
          />
        </section>
      </div>
    );
  }
  if (!review) {
    return (
      <div className="tl-page tt-tutor">
        {header}
        <section className="tt-panel tt-pad">
          <Skeleton active paragraph={{ rows: 8 }} />
        </section>
      </div>
    );
  }

  return (
    <div className="tl-page tt-tutor">
      {header}
      <Alert
        type="warning"
        showIcon
        message="Khusus tutor"
        description="Kunci jawaban dan pembahasan ini tidak boleh dibagikan ke peserta sebelum tryout ditutup."
      />

      <div className="tt-toolbar">
        <Segmented
          value={subtest}
          onChange={(v) => setSubtest(String(v))}
          options={subtests.map((code) => ({
            value: code,
            label: code.toUpperCase()
          }))}
        />
        {subtest !== 'tkp' && (
          <Segmented
            value={sort}
            onChange={(v) => setSort(v as Sort)}
            options={[
              { value: 'nomor', label: 'Urut nomor' },
              { value: 'tersulit', label: 'Paling banyak salah' }
            ]}
          />
        )}
      </div>
      {SKD_SUBTEST_NAMES[subtest] && (
        <span className="tt-muted">{SKD_SUBTEST_NAMES[subtest]}</span>
      )}

      {visible.length === 0 && (
        <section className="tt-panel tt-pad">
          <Empty />
        </section>
      )}
      {visible.map(({ q, number }) => {
        const stats = review.stats[q.question_id];
        const rate = correctRate(q, stats);
        const tkp = isTKP(q);
        return (
          <article key={q.question_id} className="tt-panel tt-question">
            <header className="tt-question-head">
              <strong>Soal {number}</strong>
              {rate !== undefined && (
                <Tag
                  color={rate >= 0.7 ? 'green' : rate >= 0.4 ? 'gold' : 'red'}
                >
                  {pct(rate)} peserta benar
                </Tag>
              )}
              {stats && (
                <span className="tt-muted">{stats.answered} menjawab</span>
              )}
            </header>
            <div className="tt-question-text">{renderTextWithMath(q.text)}</div>
            {q.image_url && (
              <img src={q.image_url} alt="" className="tt-question-img" />
            )}
            <ol className="tt-options">
              {q.options.map((option, i) => {
                const right = !tkp && option === q.correct_answer;
                const share = stats?.answered
                  ? stats.chosen[i] / stats.answered
                  : 0;
                return (
                  <li key={i} className={right ? 'is-right' : undefined}>
                    <span className="tt-option-letter">
                      {LETTERS[i] || i + 1}
                    </span>
                    <div className="tt-option-body">
                      <div className="tt-option-text">
                        {renderTextWithMath(option)}
                      </div>
                      <div className="tt-option-bar" aria-hidden="true">
                        <span style={{ width: `${share * 100}%` }} />
                      </div>
                    </div>
                    <div className="tt-option-side">
                      {tkp && q.option_scores?.[i] !== undefined && (
                        <Tag>{q.option_scores[i]} poin</Tag>
                      )}
                      {right && <Tag color="green">Kunci</Tag>}
                      <span className="tt-option-share">
                        {stats?.answered
                          ? `${pct(share)} (${stats.chosen[i]})`
                          : '–'}
                      </span>
                    </div>
                  </li>
                );
              })}
            </ol>
            {q.explanation ? (
              <Alert
                type="success"
                message="Pembahasan"
                description={<div>{renderTextWithMath(q.explanation)}</div>}
              />
            ) : (
              <span className="tt-muted">
                Belum ada pembahasan tertulis untuk soal ini.
              </span>
            )}
          </article>
        );
      })}
    </div>
  );
};

export default TutorReviewScreen;

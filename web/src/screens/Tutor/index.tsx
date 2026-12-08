import { useEffect, useState } from 'react';
import { Button, Empty, Result, Skeleton, Tag } from 'antd';
import {
  CalendarOutlined,
  FileSearchOutlined,
  FileTextOutlined,
  TeamOutlined
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';
import PageHeader from '../../components/kit/PageHeader';
import {
  getTutorPrograms,
  type TutorProgram,
  type TutorTryout
} from '../../api/tutor';
import { getErrorMessage } from '../../helpers/errorMessage';
import './Tutor.css';

const status = (t: TutorTryout) => {
  const now = dayjs();
  if (now.isBefore(dayjs(t.start_time)))
    return { label: 'Akan datang', color: 'blue' };
  if (now.isAfter(dayjs(t.end_time)))
    return { label: 'Selesai', color: 'default' };
  return { label: 'Berlangsung', color: 'green' };
};

/** The tutor's programs and the tryouts in them. */
const TutorScreen = () => {
  const navigate = useNavigate();
  const [programs, setPrograms] = useState<TutorProgram[]>();
  const [error, setError] = useState<string>();

  useEffect(() => {
    getTutorPrograms()
      .then(setPrograms)
      .catch((err) =>
        setError(getErrorMessage(err, 'Program tidak dapat dimuat'))
      );
  }, []);

  return (
    <div className="tl-page tt-tutor">
      <PageHeader
        title="Program Tutor"
        subtitle="Pembahasan tryout di program yang kamu pegang, lengkap dengan kunci, penjelasan, dan pilihan jawaban peserta."
      />

      {error ? (
        <section className="tt-panel">
          <Result status="warning" title={error} />
        </section>
      ) : !programs ? (
        <section className="tt-panel tt-pad">
          <Skeleton active paragraph={{ rows: 4 }} />
        </section>
      ) : programs.length === 0 ? (
        <section className="tt-panel tt-pad">
          <Empty description="Belum ada program yang dihubungkan ke akunmu. Hubungi admin TELISIK." />
        </section>
      ) : (
        programs.map((program) => (
          <section key={program.program_id} className="tt-panel">
            <header className="tt-panel-head">
              <h2>{program.name}</h2>
              <span className="tt-muted">{program.tryouts.length} tryout</span>
            </header>
            {program.tryouts.length === 0 ? (
              <div className="tt-pad">
                <Empty description="Belum ada tryout di program ini" />
              </div>
            ) : (
              <ul className="tt-tryouts">
                {program.tryouts.map((t) => {
                  const s = status(t);
                  return (
                    <li key={t.tryout_id} className="tt-tryout">
                      <div className="tt-tryout-main">
                        <div className="tt-tryout-title">
                          {t.title} <Tag color={s.color}>{s.label}</Tag>
                          {t.scoring_mode === 'skd' && <Tag>SKD</Tag>}
                          {!t.is_published && (
                            <Tag color="orange">Belum terbit</Tag>
                          )}
                        </div>
                        <div className="tt-tryout-meta">
                          <span>
                            <CalendarOutlined />{' '}
                            {dayjs(t.start_time).format('D MMM YYYY, HH:mm')} –{' '}
                            {dayjs(t.end_time).format('D MMM YYYY, HH:mm')}
                          </span>
                          <span>
                            <FileTextOutlined /> {t.questions} soal
                          </span>
                          <span>
                            <TeamOutlined /> {t.participants} peserta
                            mengerjakan
                          </span>
                        </div>
                      </div>
                      <Button
                        type="primary"
                        icon={<FileSearchOutlined />}
                        disabled={!t.questions}
                        onClick={() => navigate(`/tutor/tryout/${t.tryout_id}`)}
                      >
                        Buka pembahasan
                      </Button>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
        ))
      )}
    </div>
  );
};

export default TutorScreen;

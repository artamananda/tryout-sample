import parse from 'html-react-parser';
import { Image } from 'antd';
import katex from 'katex';
import 'katex/dist/katex.min.css';
window.katex = katex;

const Question = (props: { text?: string; imageUrl?: string }) => {
  return (
    <div>
      {/* Full width up to 560px so picture questions stay readable on phones. */}
      {props.imageUrl && <Image src={props.imageUrl} style={{ width: '100%', maxWidth: 560 }} />}
      <div>{parse(props.text || '<div>loading...</div>')}</div>
    </div>
  );
};

export default Question;

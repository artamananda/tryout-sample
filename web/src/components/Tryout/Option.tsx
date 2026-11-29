import { Input, Radio, RadioChangeEvent, Space, Typography } from 'antd';
import { useEffect, useState } from 'react';

const { Text } = Typography;

/**
 * Answer choices of one question. The radio value is the option's position,
 * not its text: two options with the same text used to light up together
 * when either was picked. The text is still what gets saved.
 */
const Option = (props: { initialAnswer?: number; options: string[]; setAnswer: (value: string) => void }) => {
  const options = props.options || [];
  const [selected, setSelected] = useState<number | undefined>(props.initialAnswer);

  useEffect(() => {
    setSelected(props.initialAnswer !== undefined && props.initialAnswer >= 0 ? props.initialAnswer : undefined);
  }, [props.options, props.initialAnswer]);

  const onChange = (event: RadioChangeEvent) => {
    const index = Number(event.target.value);
    setSelected(index);
    props.setAnswer(options[index]);
  };

  const hasOptions = options.some(Boolean);
  if (!hasOptions) {
    return <Input onChange={(event) => props.setAnswer(event.target.value)} />;
  }

  return (
    <Radio.Group onChange={onChange} value={selected}>
      <Space direction="vertical">
        {options.map((option, index) => (
          <Radio key={index} value={index}>
            <Text style={{ fontSize: 16 }}>{option}</Text>
          </Radio>
        ))}
      </Space>
    </Radio.Group>
  );
};

export default Option;

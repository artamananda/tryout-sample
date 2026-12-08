import { useState } from "react";
import { Button, Input, Modal, Space, Tooltip, Typography, message } from "antd";
import { CopyOutlined, ThunderboltOutlined } from "@ant-design/icons";
import { generatePassword } from "../helpers/password";

const { Paragraph } = Typography;

type Props = {
  id?: string;
  value?: string;
  onChange?: (value: string) => void;
  placeholder?: string;
};

/** Password field with a "generate" button; shows the password once generated. */
export const PasswordInput = ({ id, value, onChange, placeholder }: Props) => {
  const [visible, setVisible] = useState(false);
  const generate = () => {
    onChange?.(generatePassword());
    setVisible(true);
  };
  const copy = async () => {
    if (!value) return;
    await navigator.clipboard.writeText(value);
    message.success("Password disalin");
  };
  return (
    <Space.Compact style={{ width: "100%" }}>
      <Input.Password
        id={id}
        value={value}
        onChange={(e) => onChange?.(e.target.value)}
        placeholder={placeholder}
        autoComplete="new-password"
        visibilityToggle={{ visible, onVisibleChange: setVisible }}
        style={{ fontFamily: visible ? "ui-monospace, SFMono-Regular, Menlo, monospace" : undefined }}
      />
      <Tooltip title="Salin">
        <Button icon={<CopyOutlined />} onClick={copy} disabled={!value} aria-label="Salin password" />
      </Tooltip>
      <Button icon={<ThunderboltOutlined />} onClick={generate}>
        Buat otomatis
      </Button>
    </Space.Compact>
  );
};

/** Shows login details once, ready to paste into a chat. */
export function showLoginDetails(opts: { title: string; name: string; email: string; password: string }) {
  const webUrl = import.meta.env.VITE_WEB_URL || "";
  const text = [
    `Halo ${opts.name}, berikut akun tutor TELISIK kamu:`,
    webUrl ? `Login: ${webUrl}/login` : "",
    `Email: ${opts.email}`,
    `Password: ${opts.password}`,
    "Silakan ganti password setelah login di menu Profil Saya.",
  ]
    .filter(Boolean)
    .join("\n");
  Modal.success({
    title: opts.title,
    width: 520,
    okText: "Selesai",
    content: (
      <div>
        <p style={{ marginBottom: 8 }}>Password ini hanya ditampilkan sekali. Salin lalu kirim ke tutor.</p>
        <Paragraph
          copyable={{ text, tooltips: ["Salin info login", "Disalin"] }}
          style={{ whiteSpace: "pre-wrap", background: "#f6f8fb", border: "1px solid #e6eaf4", borderRadius: 8, padding: "10px 12px", fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace", fontSize: 13 }}
        >
          {text}
        </Paragraph>
      </div>
    ),
  });
}

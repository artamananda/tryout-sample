import { useEffect, useState } from "react";
import { Button, Upload, message } from "antd";
import { PictureOutlined } from "@ant-design/icons";

/** Photos the backend accepts (JPG, PNG, WEBP up to just under 4 MB). */
const ACCEPT = ["image/jpeg", "image/png", "image/webp"];
const MAX_SIZE = 4 * 1024 * 1024 - 64 * 1024;

type Props = {
  /** Current photo URL, shown until a new file is picked. */
  current?: string;
  value?: File;
  onChange: (file?: File) => void;
  shape?: "landscape" | "square";
};

/** Picks a photo for upload after saving, with a preview. */
const ImagePicker = ({ current, value, onChange, shape = "landscape" }: Props) => {
  const [preview, setPreview] = useState<string>();
  useEffect(() => {
    if (!value) {
      setPreview(undefined);
      return;
    }
    const url = URL.createObjectURL(value);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [value]);

  const src = preview || current;
  return (
    <div style={{ display: "flex", gap: 16, alignItems: "center", flexWrap: "wrap" }}>
      <div
        style={{
          width: shape === "square" ? 112 : 168,
          height: 112,
          borderRadius: 12,
          overflow: "hidden",
          background: "#f1f3f8",
          border: "1px dashed #cfd6e6",
          display: "grid",
          placeItems: "center",
          color: "#94a3b8",
          fontSize: 28,
          flex: "none",
        }}
      >
        {src ? <img src={src} alt="" style={{ width: "100%", height: "100%", objectFit: "cover" }} /> : <PictureOutlined />}
      </div>
      <div>
        <Upload
          accept={ACCEPT.join(",")}
          showUploadList={false}
          beforeUpload={(file) => {
            if (!ACCEPT.includes(file.type)) {
              message.error("Foto harus berformat JPG, PNG, atau WEBP");
            } else if (file.size > MAX_SIZE) {
              message.error("Ukuran foto maksimal 4 MB");
            } else {
              onChange(file);
            }
            return false;
          }}
        >
          <Button icon={<PictureOutlined />}>{src ? "Ganti foto" : "Pilih foto"}</Button>
        </Upload>
        <div style={{ marginTop: 6, fontSize: 12, color: "#64748b" }}>
          {value ? `${value.name} · diunggah saat disimpan` : "JPG, PNG, atau WEBP, maksimal 4 MB."}
        </div>
      </div>
    </div>
  );
};

export default ImagePicker;

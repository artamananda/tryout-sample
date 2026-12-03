import { useMemo, useState } from 'react';
import {
  Badge,
  Button,
  Checkbox,
  Grid,
  Input,
  InputNumber,
  Select
} from 'antd';
import {
  ClearOutlined,
  FilterOutlined,
  SearchOutlined
} from '@ant-design/icons';
import type { CPNSData } from '../../api/cpns';
import {
  EMPTY_FILTERS,
  activeFilterCount,
  fmtNumber,
  jurusanDemand,
  titleCase,
  type Filters
} from './analytics';

type Props = {
  data: CPNSData;
  filters: Filters;
  onChange: (next: Filters) => void;
};

const GAJI_OPTIONS = [5, 7, 9, 11, 13, 15].map((jt) => ({
  value: jt * 1_000_000,
  label: `≥ Rp${jt} jt / bulan`
}));

/** Every filter of the formation page. */
const FilterPanel = ({ data, filters, onChange }: Props) => {
  const set = <K extends keyof Filters>(key: K, value: Filters[K]) =>
    onChange({ ...filters, [key]: value });
  const options = (list: string[], pretty = true) =>
    list
      .map((label, value) => ({
        value,
        label: pretty ? titleCase(label) : label
      }))
      .sort((a, b) => a.label.localeCompare(b.label));

  // Majors sorted by how many seats ask for them.
  const jurusanOptions = useMemo(() => {
    const totals = jurusanDemand(data);
    return data.dict.jurusan
      .map((label, value) => ({ value, label, total: totals[value] }))
      .sort((a, b) => b.total - a.total)
      .map((o) => ({
        value: o.value,
        label: o.label,
        desc: `${fmtNumber(o.total)} kebutuhan`
      }));
  }, [data]);

  const provinsiOptions = useMemo(() => {
    const allowed = filters.wilayah.length
      ? new Set(filters.wilayah)
      : undefined;
    // Province -> island group, read from any row of that province.
    const islandOf = new Map<number, number>();
    for (const row of data.rows)
      if (row[10] >= 0 && !islandOf.has(row[10]))
        islandOf.set(row[10], row[11]);
    return data.dict.provinsi
      .map((label, value) => ({ value, label }))
      .filter(
        (o) =>
          islandOf.has(o.value) &&
          (!allowed || allowed.has(islandOf.get(o.value)!))
      )
      .sort((a, b) => a.label.localeCompare(b.label));
  }, [data, filters.wilayah]);

  const count = activeFilterCount(filters);
  // On phones the less-used filters fold away so the numbers show first.
  const isPhone = !Grid.useBreakpoint().md;
  const [more, setMore] = useState(false);
  const moreCount =
    count - (filters.q.trim() ? 1 : 0) - (filters.jurusan.length ? 1 : 0);

  return (
    <div className="fc-filters">
      <div className="fc-filter-main">
        <Input
          size="large"
          allowClear
          prefix={<SearchOutlined />}
          placeholder="Cari jabatan, instansi, unit kerja, kota, atau jurusan…"
          value={filters.q}
          onChange={(e) => set('q', e.target.value)}
        />
        <Select
          size="large"
          mode="multiple"
          allowClear
          showSearch
          maxTagCount="responsive"
          placeholder="Jurusan kamu (mis. S-1 Akuntansi)"
          value={filters.jurusan}
          onChange={(v) => set('jurusan', v)}
          optionFilterProp="label"
          options={jurusanOptions}
          optionRender={(o) => (
            <div className="fc-opt">
              <span>{o.data.label}</span>
              <small>{o.data.desc}</small>
            </div>
          )}
          virtual
        />
      </div>
      {isPhone && (
        <Button
          block
          icon={<FilterOutlined />}
          onClick={() => setMore((v) => !v)}
        >
          {more ? 'Sembunyikan filter lainnya' : 'Filter lainnya'}
          {moreCount > 0 && (
            <Badge count={moreCount} size="small" style={{ marginLeft: 6 }} />
          )}
        </Button>
      )}
      <div className="fc-filter-grid" hidden={isPhone && !more}>
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          placeholder="Pendidikan"
          value={filters.pendidikan}
          onChange={(v) => set('pendidikan', v)}
          options={options(data.dict.pendidikan, false)}
          optionFilterProp="label"
        />
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          placeholder="Instansi"
          value={filters.instansi}
          onChange={(v) => set('instansi', v)}
          options={options(data.dict.instansi, false)}
          optionFilterProp="label"
        />
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          placeholder="Wilayah"
          value={filters.wilayah}
          onChange={(v) => onChange({ ...filters, wilayah: v, provinsi: [] })}
          options={data.dict.wilayah.map((label, value) => ({ value, label }))}
        />
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          placeholder="Provinsi"
          value={filters.provinsi}
          onChange={(v) => set('provinsi', v)}
          options={provinsiOptions}
          optionFilterProp="label"
        />
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          placeholder="Jenis formasi"
          value={filters.jenis}
          onChange={(v) => set('jenis', v)}
          options={options(data.dict.jenis)}
        />
        <Select
          allowClear
          placeholder="Penghasilan"
          value={filters.gaji}
          onChange={(v) => set('gaji', v)}
          options={GAJI_OPTIONS}
        />
        <InputNumber
          min={15}
          max={60}
          placeholder="Usia kamu"
          addonAfter="tahun"
          value={filters.usia}
          onChange={(v) => set('usia', v || undefined)}
          style={{ width: '100%' }}
        />
        <div className="fc-filter-checks">
          <Checkbox
            checked={filters.disabilitas}
            onChange={(e) => set('disabilitas', e.target.checked)}
          >
            Terbuka untuk disabilitas
          </Checkbox>
          <Checkbox
            checked={filters.tanpaStr}
            onChange={(e) => set('tanpaStr', e.target.checked)}
          >
            Tanpa STR
          </Checkbox>
        </div>
      </div>
      {count > 0 && (
        <div className="fc-filter-foot">
          <span>{count} filter aktif</span>
          <Button
            size="small"
            icon={<ClearOutlined />}
            onClick={() => onChange(EMPTY_FILTERS)}
          >
            Hapus semua filter
          </Button>
        </div>
      )}
    </div>
  );
};

export default FilterPanel;

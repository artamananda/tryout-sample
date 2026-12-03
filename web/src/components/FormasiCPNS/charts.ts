import type { EChartsOption } from 'echarts';
import { fmtNumber, titleCase, type Bucket } from './analytics';

const NAVY = '#0a1452';
const BLUE = '#2b3c8a';
const AMBER = '#f6a800';
const SOFT = [
  '#2b3c8a',
  '#f6a800',
  '#3b82f6',
  '#16a34a',
  '#e11d48',
  '#7c3aed',
  '#0891b2',
  '#ea580c'
];

const tooltipKebutuhan = (params: any) => {
  const p = Array.isArray(params) ? params[0] : params;
  const data = p.data as { formasi?: number; full?: string };
  return `<b>${data.full || p.name}</b><br/>${fmtNumber(p.value)} kebutuhan · ${fmtNumber(data.formasi || 0)} formasi`;
};

const shorten = (text: string, max: number) =>
  text.length > max ? text.slice(0, max - 1) + '…' : text;

/** Horizontal bars, largest on top. */
export function hBar(
  buckets: Bucket[],
  limit: number,
  opts: {
    color?: string;
    labelWidth?: number;
    title?: boolean;
    compact?: boolean;
  } = {}
): EChartsOption {
  const list = buckets.slice(0, limit).reverse();
  const labelWidth = opts.compact ? 120 : (opts.labelWidth ?? 170);
  return {
    grid: { left: 8, right: 56, top: 8, bottom: 8, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: tooltipKebutuhan
    },
    // Each bar carries its own number, so the value axis needs no labels.
    xAxis: { type: 'value', axisLabel: { show: false } },
    yAxis: {
      type: 'category',
      data: list.map((b) =>
        opts.title === false ? b.label : titleCase(b.label)
      ),
      axisLabel: {
        width: labelWidth,
        overflow: 'truncate',
        color: '#334155',
        fontSize: opts.compact ? 11 : 12
      }
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 18,
        itemStyle: { color: opts.color || BLUE, borderRadius: [0, 6, 6, 0] },
        label: {
          show: true,
          position: 'right',
          color: '#475569',
          formatter: (p: any) => fmtNumber(p.value)
        },
        data: list.map((b) => ({
          value: b.kebutuhan,
          formasi: b.formasi,
          full: titleCase(b.label)
        }))
      }
    ]
  };
}

/** Vertical bars in the given order (bands). */
export function vBar(buckets: Bucket[], color = BLUE): EChartsOption {
  return {
    grid: { left: 8, right: 8, top: 28, bottom: 8, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: tooltipKebutuhan
    },
    xAxis: {
      type: 'category',
      data: buckets.map((b) => b.label),
      axisLabel: {
        interval: 0,
        color: '#334155',
        fontSize: 11,
        hideOverlap: false
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: (v: number) => (v >= 1000 ? `${v / 1000}rb` : `${v}`)
      }
    },
    series: [
      {
        type: 'bar',
        barMaxWidth: 42,
        itemStyle: { color, borderRadius: [6, 6, 0, 0] },
        label: {
          show: true,
          position: 'top',
          color: '#475569',
          fontSize: 11,
          formatter: (p: any) => fmtNumber(p.value)
        },
        data: buckets.map((b) => ({ value: b.kebutuhan, formasi: b.formasi }))
      }
    ]
  };
}

/** Donut with the share of each part. */
export function donut(buckets: Bucket[], center: string): EChartsOption {
  const total = buckets.reduce((sum, b) => sum + b.kebutuhan, 0);
  return {
    color: SOFT,
    tooltip: {
      trigger: 'item',
      formatter: (p: any) =>
        `<b>${p.name}</b><br/>${fmtNumber(p.value)} kebutuhan (${p.percent.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%)`
    },
    legend: {
      bottom: 0,
      type: 'plain',
      itemWidth: 10,
      itemHeight: 10,
      textStyle: { fontSize: 11 }
    },
    title: {
      text: fmtNumber(total),
      subtext: center,
      left: 'center',
      top: '34%',
      textStyle: { fontSize: 20, fontWeight: 800, color: NAVY },
      subtextStyle: { fontSize: 11, color: '#64748b' }
    },
    series: [
      {
        type: 'pie',
        radius: ['52%', '74%'],
        center: ['50%', '44%'],
        avoidLabelOverlap: true,
        label: { show: false },
        itemStyle: { borderColor: '#fff', borderWidth: 2 },
        data: buckets.map((b) => ({
          name: titleCase(b.label),
          value: b.kebutuhan
        }))
      }
    ]
  };
}

export const COLORS = { NAVY, BLUE, AMBER, GREEN: '#16a34a' };

export { shorten };

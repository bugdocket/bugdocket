import { Bar, BarChart } from 'recharts'
import { ChartContainer, ChartTooltip, ChartTooltipContent, type ChartConfig } from '@/components/ui/chart'
import { formatDay } from '@/lib/time'
import type { TrendBucket } from '@/lib/api'

const chartConfig = {
  count: { label: 'Events', color: 'var(--primary)' },
} satisfies ChartConfig

export function TrendChart({
  trend = [],
  onSelectDate,
}: {
  trend: TrendBucket[]
  onSelectDate?: (date: string) => void
}) {
  if (!trend.length) {
    return <p className="text-sm text-muted-foreground">No events in the last 28 days.</p>
  }
  return (
    <div>
      <p className="mb-2 text-xs font-medium text-muted-foreground">Last 28 days</p>
      <ChartContainer config={chartConfig} className="aspect-auto h-24 w-full">
        <BarChart
          data={trend}
          onClick={(state) => {
            const index = typeof state.activeIndex === 'number' ? state.activeIndex : undefined
            const date = index !== undefined ? trend[index]?.date : undefined
            if (date) onSelectDate?.(date)
          }}
        >
          <ChartTooltip
            content={<ChartTooltipContent labelFormatter={(value) => formatDay(String(value))} />}
          />
          <Bar dataKey="count" fill="var(--color-count)" radius={[2, 2, 0, 0]} cursor="pointer" />
        </BarChart>
      </ChartContainer>
    </div>
  )
}

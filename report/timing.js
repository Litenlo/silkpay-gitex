// The interval before a delayed release can include an entire closed night.
// Keep release records for inspection, but only time handoffs with an outcome.
export const recorded = (w) => w.result === 'submitted' || w.result === 'rework';

function union(windows) {
  const ranges = [];
  for (const { start, end } of [...windows].sort((a, b) => a.start - b.start)) {
    const prev = ranges.at(-1);
    if (prev && prev.end >= start) prev.end = Math.max(prev.end, end);
    else ranges.push({ start, end });
  }
  return ranges;
}
const duration = (ranges) => ranges.reduce((sum, w) => sum + w.end - w.start, 0);

export function buildClock(data) {
  const stages = data.tickets.flatMap((t) => t.work.filter(recorded));
  const ranges = union(stages);
  // Project wall timestamps onto a continuous axis with gaps removed. The
  // original timestamps remain available in the ticket and the JSON download.
  function project(ms) {
    let n = 0;
    for (const w of ranges) {
      if (ms <= w.start) break;
      n += Math.min(ms, w.end) - w.start;
    }
    return n;
  }
  const agents = data.agents.map((agent) => ({
    ...agent,
    stageMs: duration(union(stages.filter((w) => w.role === agent.id))),
  }));
  const tickets = data.tickets.map((ticket) => ({
    key: ticket.key,
    title: ticket.title,
    created: project(ticket.created),
    finished: project(ticket.finished),
    work: ticket.work.filter(recorded).map((w) => ({
      role: w.role,
      result: w.result,
      start: project(w.start),
      end: project(w.end),
    })),
  }));
  return {
    tickets,
    agents,
    stageMs: duration(ranges),
    agentMs: agents.reduce((sum, a) => sum + a.stageMs, 0),
  };
}

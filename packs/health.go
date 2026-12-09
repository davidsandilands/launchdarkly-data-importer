package packs

// HealthMetric is a metric the exporter emits for every pack. The exporter
// builds its descriptors from this list and the generated docs read it, so
// the two cannot disagree.
type HealthMetric struct {
	Name    string
	Help    string // # HELP text
	Meaning string // fuller explanation for the docs
	Labels  []string
}

// HealthMetrics lists the pack health metrics in documentation order.
var HealthMetrics = []HealthMetric{
	{
		Name:    "launchdarkly_pack_info",
		Help:    "Data pack loaded by the exporter. Value is always 1.",
		Meaning: "Always 1. Shows which contract version is being served.",
		Labels:  []string{"pack", "version"},
	},
	{
		Name:    "launchdarkly_pack_fetch_success",
		Help:    "1 if the last LaunchDarkly API fetch for this metric succeeded, else 0. Values from the last good fetch are still served on failure.",
		Meaning: "1 if the last API fetch for that metric succeeded. On failure the exporter keeps serving the last good values and sets this to 0.",
		Labels:  []string{"pack", "metric"},
	},
	{
		Name:    "launchdarkly_pack_fetch_timestamp_seconds",
		Help:    "Unix time of the last successful LaunchDarkly API fetch for this metric.",
		Meaning: "Unix time of the last successful fetch.",
		Labels:  []string{"pack", "metric"},
	},
	{
		Name:    "launchdarkly_pack_sample_timestamp_seconds",
		Help:    "Unix time of the LaunchDarkly data point (the latest row returned) that the metric values come from.",
		Meaning: "Unix time of the LaunchDarkly data point the values come from: the latest daily row returned.",
		Labels:  []string{"pack", "metric"},
	},
}

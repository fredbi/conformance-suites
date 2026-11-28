---
title: Consensus report
weight: 30
description: |
  YAML parsers read the compact YAML corpus: where they agree with it, and with each other.
---

The consensus report compares {{% siteparam "metrics.yaml_consensus_parsers" %}} YAML parsers on every case of the compact YAML corpus. For each parser it
scores the verdict (accept or reject), the loaded value and the round trip against the corpus, and lists the cases
on which the parsers disagree, by tag and by feature.

{{< consensus >}}

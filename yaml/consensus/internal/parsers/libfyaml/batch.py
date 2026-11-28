# SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
# SPDX-License-Identifier: Apache-2.0
#
# Reads one JSON line per document on stdin, {"src": "<base64>", "mode": "1.2"}, loads every document in it with
# libfyaml's Python binding, and writes one JSON line per input on stdout: {"docs": ["<json>", ...]} when libfyaml
# reads the stream, {"error": "<the last line of the traceback>"} when it raises.
#
# A stream libfyaml reads also gets a round trip, {"roundTrip": {"result": ...}}: each document written back with
# libfyaml.dumps, read again with loads_all, and compared with the first reading in the binding's own types: the kind
# of each node and its scalar value, a NaN equal to a NaN, a mapping's entries matched whatever their order.
#
# The interpreter and the binding load once for the whole run: that costs about 18 ms, as much as reading a document.
import base64
import json
import math
import sys
import traceback

import libfyaml

MAX_YAML = 2048


def last_line(e):
    return traceback.format_exception_only(e)[-1].strip()


def kind(v):
    for name in ("mapping", "sequence", "null", "bool", "int", "float", "string"):
        if getattr(v, "is_" + name)():
            return name
    return "other"


def same(a, b):
    """same compares two readings in the binding's types."""
    ka, kb = kind(a), kind(b)
    if ka != kb:
        return False
    if ka == "sequence":
        return len(a) == len(b) and all(same(a[i], b[i]) for i in range(len(a)))
    if ka == "mapping":
        left, right = list(a.keys()), list(b.keys())
        if len(left) != len(right):
            return False
        unmatched = list(right)
        for k in left:
            match = next((r for r in unmatched if same(k, r)), None)
            if match is None or not same(a[k], b[match]):
                return False
            unmatched.remove(match)
        return True
    x, y = a.to_python(), b.to_python()
    if ka == "float" and math.isnan(x) and math.isnan(y):
        return True
    return x == y


def round_trip(docs, mode):
    for i, doc in enumerate(docs):
        try:
            text = libfyaml.dumps(doc)
        except Exception as e:  # the encoder's failure is the result
            return {"result": "unwritable", "doc": i, "message": last_line(e)}
        cut = text if len(text) <= MAX_YAML else text[:MAX_YAML] + "\n..."
        try:
            again = list(libfyaml.loads_all(text, mode=mode))
        except Exception as e:
            return {"result": "unreadable", "doc": i, "yaml": cut, "message": last_line(e)}
        try:
            if len(again) != 1 or not same(doc, again[0]):
                shown = libfyaml.json_dumps(again[0]) if len(again) == 1 else "%d documents" % len(again)
                return {"result": "different", "doc": i, "yaml": cut, "again": shown}
        except RecursionError:
            return {"result": "cyclic", "doc": i}
    return {"result": "same"}


for line in sys.stdin:
    request = json.loads(line)
    # An empty document arrives as null: Go writes an empty []byte that way.
    src = base64.b64decode(request.get("src") or "").decode("utf-8", "surrogateescape")
    try:
        mode = request.get("mode", "1.2")
        read = list(libfyaml.loads_all(src, mode=mode))
        answer = {"docs": [libfyaml.json_dumps(doc) for doc in read]}
        answer["roundTrip"] = round_trip(read, mode)
    except Exception as e:  # every failure of the binding is an answer about this document
        answer = {"error": last_line(e)}
    sys.stdout.write(json.dumps(answer) + "\n")
    sys.stdout.flush()

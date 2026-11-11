# Third-party implementation notices

The accepted engine includes TT move-preservation semantics adapted from
sroelants/simbelmyne, PR217, tested revision
0d1a07a927dcbdb388e5647590ed062f55adb86f, accepted as Tabby trial108 on
November11,2026. Original implementation and complete diff are preserved in the
evidence. Upstream license: GNU GPL version3; see Simbelmyne-PR217-GPL3.txt.

https://github.com/sroelants/simbelmyne/pull/217

Tabby modifications: translate Rust Option/Move and separate main/qsearch code
to the existing Go mailbox search; preserve matching TT moves at fail-low nodes,
store absent moves, and enable nonroot IIR for matching moveless entries. Retain
the host replacement policy and pre-existing root TT-miss IIR. The exact tested
source and executable are distributed together. Existing Tabby attribution and
Git history are retained.

The separate Minke PR41 MIT notice is research provenance for rejected trial107;
that implementation is not part of champion108.

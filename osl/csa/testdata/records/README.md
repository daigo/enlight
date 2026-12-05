Copied verbatim (byte-identical, same filenames) from
`shogi-server-go/tests-integ/records/` on 2026-07-11, which is itself a
verbatim copy of `shogi-server-py/tests-integ/records/`; `curate.py` in the
py repo remains the curation tool of record. The 56 wdoor floodgate records
span every logic-judged end type (`toryo`, `sennichite`, `oute_sennichite`,
`kachi`, `illegal kachi`, `illegal move`, `uchifuzume`, `max_moves`).

The shogi-server suites replay these through a live server; here
`TestJudgeRecords` (game_record_judge_test.go) replays them directly through
the osl judging primitives. If the corpus is re-curated upstream, re-copy it
here.

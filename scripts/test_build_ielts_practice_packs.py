import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
import zipfile

import build_ielts_practice_packs as bank


class ReadingPackTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.folder = Path(tmp.name)

    def group(self, html, answers, kind="sentence_completion", numbers=None):
        g = {"groupId": "g", "bodyHtml": html, "kind": kind, "questionIds": list(answers)}
        return bank.parse_question_group(g, bank.parse_html(html), answers, {}, {}, numbers or {}, self.folder, {})

    def build(self, body, answers, numbers, kind="sentence_completion", frequency="高频"):
        source = {
            "examId": "demo",
            "meta": {"title": "Demo", "category": "P1"},
            "passage": {"blocks": [{"bodyHtml": "<h3>Demo</h3><p>A village beside the sea.</p>"}]},
            "questionDisplayMap": numbers,
            "questionGroups": [{"groupId": "g", "questionIds": list(answers), "bodyHtml": body, "kind": kind}],
            "answerKey": answers,
        }
        path = self.folder / "demo.js"
        path.write_text("exams.register(" + json.dumps(source) + ");", encoding="utf-8")
        entry = bank.build_pack("demo", path, self.folder / "no-explanation", self.folder,
                                {"frequency": frequency}, self.folder)
        archive = self.folder / entry["downloadUrl"]
        self.assertEqual(entry["sha256"], hashlib.sha256(archive.read_bytes()).hexdigest())
        with zipfile.ZipFile(archive) as z:
            test = json.loads(z.read("test.json"))
            self.assertEqual(entry["questionsSha256"], json.loads(z.read("manifest.json"))["questionsSha256"])
        return entry, test["reading"]["passages"][0]

    def test_timeline_keeps_year_and_event_together(self):
        html = """<h4>Questions 7–8</h4>
        <p>Complete the notes. Write ONE WORD OR A NUMBER for each answer.</p>
        <h5>A journey</h5><p><strong>7</strong> <input name="q7"></p>
        <p>moved to a coastal town</p><p>Worked as a <strong>8</strong> <input name="q8">.</p>
        <p>1910</p><p>left the town</p><p>1911–1915</p><p>travelled abroad</p>"""
        g = self.group(html, {"q7": "1902", "q8": "cook"})
        self.assertEqual(g["layout"], "notes")
        self.assertEqual(g["instruction"], "Complete the notes. Write ONE WORD OR A NUMBER for each answer.")
        self.assertEqual(g["questions"][0]["prompt"], "_____ — moved to a coastal town")
        self.assertNotIn("headingBoldRunes", g["notesBlocks"][0])
        self.assertEqual(g["notesBlocks"][1], {"heading": "{{7}} — moved to a coastal town", "headingBoldRunes": 0,
                                               "bullets": ["Worked as a {{8}}."]})
        self.assertEqual(g["notesBlocks"][2]["heading"], "1910 — left the town")
        self.assertEqual(g["notesBlocks"][3]["heading"], "1911–1915 — travelled abroad")
        self.assertEqual([row["headingBoldRunes"] for row in g["notesBlocks"][1:]], [0, 0, 0])

    def test_timeline_keeps_only_explicit_emphasis(self):
        html = """<h4>Questions 1–2</h4><p>Complete the notes.</p><h5>Early life</h5>
        <p><strong>1911–1915</strong></p><p>travelled abroad</p>
        <p>Worked in <input name="q1">.</p>
        <p>1920</p><p>Studied <input name="q2">.</p>"""
        g = self.group(html, {"q1": "Rome", "q2": "music"})
        title, dated, plain = g["notesBlocks"]
        self.assertNotIn("headingBoldRunes", title)
        self.assertEqual(dated["heading"], "1911–1915 — travelled abroad")
        self.assertEqual(dated["headingBoldRunes"], len("1911–1915"))
        self.assertEqual(plain["heading"], "1920")
        self.assertEqual(plain["headingBoldRunes"], 0)
        reading = {"passages": [{"groups": [g]}]}
        before = bank.question_digest(reading, {})
        del plain["headingBoldRunes"]
        self.assertEqual(before, bank.question_digest(reading, {}))
        plain["heading"] = "1921"
        self.assertNotEqual(before, bank.question_digest(reading, {}))

    def test_question_numbers_preserve_years_and_other_counts(self):
        self.assertEqual(bank.strip_question_number("1908 — returned home", 19), "1908 — returned home")
        self.assertEqual(bank.strip_question_number("12 writers arrived", 4), "12 writers arrived")
        self.assertEqual(bank.strip_question_number("7. 1908 — returned home", 7), "1908 — returned home")

    def test_short_answer_keeps_stem_after_punctuation(self):
        group = self.group('<div class="question-item"><p><strong>7</strong> Which U.S. city?</p>'
                           '<input name="q7"></div>', {"q7": "Boston"})
        self.assertEqual(group["questions"][0]["prompt"], "Which U.S. city? _____")
        with self.assertRaisesRegex(ValueError, "no context"):
            self.group('<p>7 <input name="q7"></p>', {"q7": "missing"})

    def test_matching_header_labels_and_text_key(self):
        group = self.group('<table class="matching-table"><tr><th></th><th>A. Blue</th><th>B. Red</th></tr>'
                           '<tr><td>7 The colour of the sky</td><td><input type="radio" name="q7" value="A"></td>'
                           '<td><input type="radio" name="q7" value="B"></td></tr></table>',
                           {"q7": "Blue"}, "table_completion")
        self.assertEqual(group["questions"][0]["type"], "match")
        self.assertEqual(group["questions"][0]["answers"], ["A"])
        self.assertEqual(group["referenceBox"]["items"][0], {"key": "A", "text": "Blue"})

    def test_split_embedded_groups_do_not_drop_controls(self):
        g = {"groupId": "g", "questionIds": ["q1", "q2"],
             "leadHtml": '<div class="question-group"><input name="q1" type="radio"></div>',
             "bodyHtml": '<div class="question-group"><input name="q2" type="text"></div>'}
        groups = [s for s, _ in bank.question_sections(g)]
        self.assertEqual([s["questionIds"] for s in groups], [["q1"], ["q2"]])
        self.assertEqual([s["kind"] for s in groups], ["single_choice", "short_answer"])
        g["questionIds"].append("q3")
        with self.assertRaises(ValueError):
            list(bank.question_sections(g))

    def test_shared_checkbox_range_and_group_explanations(self):
        body = '<p>Which THREE things?</p>' + "".join(
            f'<label><input type="checkbox" name="q12" value="{k}">{k}. Choice</label>' for k in "ABCD")
        _, passage = self.build(body, {"q12": ["A", "B", "D"]}, {"q12": "38–40"}, "multi_choice")
        rows = passage["groups"][0]["questions"]
        self.assertEqual([(q["number"], q["answers"]) for q in rows], [(38, ["A"]), (39, ["B"]), (40, ["D"])])
        exp = bank.extract_explanations({"questionExplanations": [
            {"sectionTitle": "Questions 38–40", "text": "Group rationale", "items": []}]})
        self.assertEqual(exp, dict.fromkeys([38, 39, 40], "Group rationale"))
        with self.assertRaisesRegex(ValueError, "unavailable"):
            self.build(body, {"q12": ["A", "B", "X"]}, {"q12": "38–40"}, "multi_choice")

    def test_passage_in_alternate_field_and_paragraph_markers(self):
        source = {"passage": {"blocks": [{"bodyHtml": "<h3>Travel</h3><h4>Part one</h4>"
                    "<p>A village by the sea.</p><h4>B</h4><p>Fifty years later.</p>"
                    '<p><span class="paragraph-label">C</span> The end.</p>'}]}}
        title, subtitle, _, paras, _ = bank.parse_passage(source, self.folder, {})
        self.assertEqual((title, subtitle), ("Travel", "Part one"))
        self.assertEqual(paras, [{"text": "A village by the sea."}, {"label": "B", "text": "Fifty years later."},
                                 {"label": "C", "text": "The end."}])
        with self.assertRaisesRegex(ValueError, "missing reading passage"):
            bank.parse_passage({"passage": {"blocks": []}}, self.folder, {})

    def test_reproducible_zip_and_separate_question_identity(self):
        args = ('<p>Built in <input name="q1">.</p>', {"q1": "1900"}, {"q1": 1})
        original, passage = self.build(*args)
        again, _ = self.build(*args)
        self.assertEqual(original, again)
        relabelled, _ = self.build(*args, frequency="低频")
        self.assertNotEqual(original["contentSha256"], relabelled["contentSha256"])
        self.assertEqual(original["questionsSha256"], relabelled["questionsSha256"])
        changed = copy.deepcopy(passage)
        changed["groups"][0]["questions"][0]["explanation"] = "Because"
        def identity():
            return bank.question_digest({"durationMinutes": 20, "passages": [changed]}, {})
        self.assertEqual(original["questionsSha256"], identity())
        changed["groups"][0]["questions"][0]["answers"] = ["1910"]
        self.assertNotEqual(original["questionsSha256"], identity())

"""Confere a instalação restaurada contra o ZIP obtido pelo navegador."""
import csv
import hashlib
import io
import json
import os
from pathlib import Path
from urllib.request import Request, urlopen
from zipfile import ZipFile

work = Path(os.environ["PILOT_DIR"])
base = "http://localhost:" + os.environ["PORT"]
login = Request(base + "/entrar", data=(work / "conta.json").read_bytes(),
                headers={"Origin": base, "Content-Type": "application/json"})
with urlopen(login) as response:
    cookie = response.headers["Set-Cookie"].split(";")[0]


def get(path):
    with urlopen(Request(base + path, headers={"Cookie": cookie})) as response:
        return response.read()


home = json.loads(get("/hoje"))
family, = home["familias"]
assert family["nome"] == "Casa Verde" and family["gastos_centavos"] == 9002
assert set(family["responsaveis"]) == {"Ana", "João"}
restored = get("/exportacao?familia=" + family["id"])
assert restored == (work / "antes.zip").read_bytes(), "Os arquivos ZIP divergem"
with ZipFile(io.BytesIO(restored)) as archive:
    assert archive.testzip() is None
    data = {}
    for name in archive.namelist():
        if not name.endswith(".json"):
            continue
        table = name[:-5]
        data[table] = json.loads(archive.read(name))
        rows = csv.DictReader(io.StringIO(archive.read(table + ".csv").decode()))
        assert rows.fieldnames == list(data[table][0])
        assert len(list(rows)) == len(data[table])
    assert len(data) == 12
    assert len(data["pesagens"]) == 4
    assert {dog["nome"] for dog in data["caes"]} == {"Mel", "Lua", "Bento"}
    for dog in data["caes"]:
        image = archive.read(dog["foto"])
        assert dog["foto"] == "fotos/" + hashlib.sha256(image).hexdigest() + ".jpg"
        assert get("/caes/" + dog["id"] + "/foto") == image
    activities = data["atividades"]
    assert {a["tipo"] for a in activities} == {"medicamento", "refeicao", "passeio", "tarefa"}
    dose, = [a for a in activities if a["tipo"] == "medicamento"]
    assert dose["dose"] == "0.125" and dose["ocorrencia_id"]
    authors = {op["id"]: op["autor"] for op in data["operacoes"]}
    assert {authors[a["operacao_id"]] for a in activities} == {m["usuario_id"] for m in data["membros"]}
    assert len(data["despesas"]) == 2
    for expense in data["despesas"]:
        shares = [r["centavos"] for r in data["rateios"] if r["operacao_id"] == expense["operacao_id"]]
        assert sum(shares) == expense["centavos"]
print("ZIP idêntico. Conferidos os 12 pares JSON/CSV, fotos, autoria, cuidados e rateios.")

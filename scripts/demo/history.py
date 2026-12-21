"""Histórico de exemplo para o relatório do GIF, datado em relação a hoje.

Uso: python3 scripts/demo/history.py <diretório de dados>   (make gif)
"""

import json
import sys
from datetime import datetime, timedelta
from pathlib import Path

# focos por dia, de hoje para trás; o zero interrompe a sequência
FOCUSES = [5, 7, 4, 8, 6, 2, 3, 6, 5, 0, 4, 7, 3, 5, 6, 2, 4, 5]

now = datetime.now().astimezone()
target = Path(sys.argv[1]) / "tools-cli" / "pomodoro-history.jsonl"
target.parent.mkdir(parents=True, exist_ok=True)
with target.open("w", encoding="utf-8") as history:
    for days_ago, count in enumerate(FOCUSES):
        end = now - timedelta(days=days_ago)
        for _ in range(count):
            line = {"end": end.isoformat(timespec="seconds"), "minutes": 25}
            history.write(json.dumps(line) + "\n")

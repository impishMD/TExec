"""Observe resolved debug messages without changing scheduling or stdout callbacks."""
import json
import os
from importlib.machinery import PathFinder
from importlib.util import module_from_spec

from ansible.plugins import strategy
from ansible.utils.display import Display

# The loader registers short strategy names in the same namespace as builtins.
# Resolve the original from Ansible's own package, never via the plugin path.
_spec = PathFinder.find_spec(__name__, strategy.__path__)
_builtin = module_from_spec(_spec)
_spec.loader.exec_module(_builtin)


def _messages(result):
    task = result.task if hasattr(result, "task") else result._task
    if (task.action not in ("debug", "ansible.builtin.debug", "ansible.legacy.debug")
            or "texec_notify" not in task.tags or task.no_log
            or "msg" not in task.args or "var" in task.args):
        return
    if hasattr(result, "utr"):
        if result.utr.no_log:
            return
        data = result.utr.as_result_dict(for_callback=True)
        host = result.host.name
    elif hasattr(result, "as_callback_task_result"):
        data = result.as_callback_task_result().result
        host = result.host.name
    else:
        data = result._result
        host = result._host.name
    if data.get("_ansible_no_log") or "censored" in data:
        return
    for item in data.get("results", [data]):
        if any(item.get(k) for k in ("skipped", "failed", "unreachable", "_ansible_no_log", "censored")):
            continue
        msg = item.get("msg")
        if msg is None:
            continue
        if not isinstance(msg, str):
            msg = json.dumps(msg, ensure_ascii=False)
        if msg.strip():
            yield json.dumps([host[:256], msg[:4096]], ensure_ascii=False).encode() + b"\n"


class StrategyModule(_builtin.StrategyModule):
    def _process_pending_results(self, *args, **kwargs):
        results = super()._process_pending_results(*args, **kwargs)
        for result in results:
            try:
                for line in _messages(result):
                    os.write(3, line)
            except Exception:
                # A reporting error must never change play execution or expose the result.
                Display().warning("TExec could not collect a tagged debug message")
        return results

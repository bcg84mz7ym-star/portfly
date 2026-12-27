"""Linux terminal regression, using only an owned loopback listener."""
import os
import socket
import subprocess as sp
import time
import uuid
from pathlib import Path
root = Path(__file__).resolve().parents[1]
name = 'portfly-' + uuid.uuid4().hex
captures = os.environ.get("PORTFLY_CAPTURE_DIR")

def capture(label):
    if captures:
        Path(captures).mkdir(parents=True, exist_ok=True)
        (Path(captures) / f"{label}.txt").write_text(pane(), encoding="utf-8")
def tm(*args):
    return sp.check_output(['tmux','-L',name,*args], text=True)
def keys(*args): tm('send-keys',*args)
def pane(): return tm('capture-pane','-p')
def see(s):
    for _ in range(150):
        frame = pane()
        if s in frame:
            return frame
        time.sleep(.025)
    raise AssertionError((s,frame))
with socket.socket() as listener, socket.socket() as second:
    listener.bind(('127.0.0.1',0))
    listener.listen()
    port=listener.getsockname()[1]
    second.bind(('127.0.0.1',0))
    second.listen()
    other=second.getsockname()[1]
    try:
        tm('new-session','-d','-x','80','-y','24','-c',str(root),'bash --noprofile --norc')
        env = 'env -u NO_COLOR PORTFLY_ASCII=0 LC_ALL=C.UTF-8' if captures else 'NO_COLOR=1 PORTFLY_ASCII=1'
        keys(f'before=$(stty -g); {env} ./bin/portfly; [ "$before" = "$(stty -g)" ] && printf "RESTORED%s\\n" OK','Enter')
        see('Mode: Standard'); capture('01-setup'); keys('-l','127.0.0.1'); keys('Tab','Space','Tab'); see('Custom ports:'); keys('-l',f'{port},{other},{port}');keys('Enter','Enter','Enter')
        see('IP: 127.0.0.1');see(f'Custom ports (2): {port}, {other}');see('c connect'); capture('02-confirmation')
        keys('?'); see('KEYBOARD HELP'); capture('03-help'); keys('?'); see('c connect')
        def expect_no_connection():
            listener.settimeout(.2)
            try:
                unexpected,_=listener.accept()
            except TimeoutError:
                return
            unexpected.close()
            raise AssertionError('TCP connection before visible confirmation')
        expect_no_connection()
        for w,h in ((31,24),(80,11)):
            tm('resize-window','-x',str(w),'-y',str(h));see('Resize terminal')
            keys('Enter','c');expect_no_connection()
        tm('resize-window','-x','80','-y','24');see('c connect')
        expect_no_connection()
        keys('c');wide=see('Complete: 2/2 completed, 0 unchecked');capture('04-results');keys('c')
        for sock in (listener, second):
            sock.settimeout(1)
            c,_=sock.accept()
            with c:
                c.settimeout(1)
                assert c.recv(1)==b''
            sock.settimeout(.2)
            try:
                extra,_=sock.accept()
            except TimeoutError:
                pass
            else:
                extra.close()
                raise AssertionError('more than one TCP connection per port')
        tm('resize-window','-x','40','-y','24');see('No payload sent.');capture('05-results-40-columns')
        tm('resize-window','-x','80','-y','24')
        for _ in range(120):
            if pane()==wide: break
            time.sleep(.025)
        else: raise AssertionError('wide frame did not restore after resize')
        keys('n');see('Mode: Standard');keys('C-c');see('RESTOREDOK')
        print('PASS: Bash/tmux loopback confirmation, two deduplicated ports, one connection each, zero payload, resize, reset, terminal restored')
    finally:
        tm('kill-server')

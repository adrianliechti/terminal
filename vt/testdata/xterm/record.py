#!/usr/bin/env python3
"""Records what the original xterm shows after random sessions, for
TestXtermSessions. It needs xterm and Xvfb:

    Xvfb :77 & DISPLAY=:77 ./record.py SEED COUNT OUT.json

Where this terminal differs on purpose, the session was left out of
sessions.json: a wide character that does not fit at the end of a line blanks
the last cell, one that lost a half leaves a blank, and a tab does not go back
to the right margin."""
import json, os, random, re, select, subprocess, sys, tempfile, termios, time, tty

COLS, ROWS = 20, 8


def session(r,cols,rows):
    out=[]
    n=lambda m: r.choice(['',str(r.randint(0,3)),str(r.randint(1,m)),str(r.randint(1,m+3))])
    words=['abc','hello world','漢字','x漢y','|','the quick brown fox jumps over the lazy dog','lqqk','~','漢']
    def csi(final,k=1,inter='',pre=''):
        return '\x1b['+pre+';'.join(n(cols if i%2 else rows) for i in range(k))+inter+final
    pick=[
      (30,lambda: r.choice(words)),
      (4,lambda: r.choice(words)*r.randint(1,4)),
      (10,lambda: r.choice(['\r\n','\n','\r','\b','\t','\x0b','\x0c'])),
      (12,lambda: csi(r.choice('Hf'),2)),
      (12,lambda: csi(r.choice('ABCDEFG`ade'))),
      (8,lambda: '\x1b['+r.choice(['','0','1','2'])+r.choice('JK')),
      (12,lambda: csi(r.choice('@PXLMST'))),
      (4,lambda: csi(r.choice('IZb'))),
      (6,lambda: '\x1b'+r.choice('DEMH78')),
      (4,lambda: csi('r',2)),
      (3,lambda: '\x1b[?69h'+csi('s',2)),
      (1,lambda: '\x1b[?69l'),
      (4,lambda: '\x1b[?'+r.choice(['6','7','45','1047','1049','47'])+r.choice('hl')),
      (2,lambda: '\x1b['+r.choice(['4','20'])+r.choice('hl')),
      (1,lambda: '\x1b['+r.choice(['0','3',''])+'g'),
      (2,lambda: '\x1b'+r.choice(['(0','(B',')0','6','9'])),
      (1,lambda: r.choice(['\x0e','\x0f'])),
      (2,lambda: csi(r.choice(['}','~']),1,"'")),
      (2,lambda: csi(r.choice(['z','{']),4,'$')),
      (1,lambda: '\x1b['+str(r.randint(33,120))+';'+';'.join(n(rows) for _ in range(4))+'$x'),
      (1,lambda: csi('v',8,'$')),
      (1,lambda: '\x1b['+r.choice(['0','1','2'])+'"q'),
      (1,lambda: '\x1b[?'+r.choice(['','0','1','2'])+r.choice('JK')),
      (1,lambda: r.choice(['\x1b[!p','\x1b#8','\x1b[s','\x1b[u'])),
    ]
    w=[p[0] for p in pick]
    for _ in range(r.randint(5,45)): out.append(r.choices(pick,w)[0][1]())
    return ''.join(out)


def play(src, prn, dst):
    """Runs in xterm."""
    fd=os.open('/dev/tty',os.O_RDWR); old=termios.tcgetattr(fd); tty.setraw(fd)
    def send(s): 
        b=s.encode()
        while b: b=b[os.write(fd,b):]
    def ask():
        send('\x1b[6n'); buf=b''; t=time.time()
        while not re.search(rb'\x1b\[(\d+);(\d+)R$',buf):
            if select.select([fd],[],[],2)[0]: buf+=os.read(fd,1000)
            elif time.time()-t>4: return None
        m=re.search(rb'\x1b\[(\d+);(\d+)R$',buf); return [int(m[1]),int(m[2])]
    res=[]
    for s in json.load(open(src)):
        open(prn,'w').close()
        send('\x1b[?47h\x1b[!p\x1b[H\x1b[2J\x1b7\x1b[?47l\x1bc'+s+'\x18')
        cur=ask()
        send('\x1b[?69l\x1b[r\x1b[?19h\x1b[?10i'); ask()
        for _ in range(100):
            d=open(prn,encoding='utf8',errors='replace').read()
            if d.count('\n')>=8: break
            time.sleep(.001)
        res.append({'in':s,'cursor':cur,'screen':d})
    json.dump(res,open(dst,'w'),ensure_ascii=True)
    termios.tcsetattr(fd,termios.TCSADRAIN,old)


def main():
    if sys.argv[1] == '--play':
        return play(*sys.argv[2:])
    seed, count, out = int(sys.argv[1]), int(sys.argv[2]), os.path.abspath(sys.argv[3])
    r = random.Random(seed)
    with tempfile.TemporaryDirectory() as tmp:
        src, prn = tmp + '/in', tmp + '/print'
        with open(src, 'w') as f:
            json.dump([session(r, COLS, ROWS) for _ in range(count)], f)
        resources = ['printerCommand: cat > ' + prn, 'printerAutoClose: true', 'precompose: false',
                     'printAttributes: 0', 'printerNewLine: true', 'decTerminalID: 520']
        args = [a for x in resources for a in ('-xrm', '*' + x)]
        subprocess.run(['xterm', '-fn', '6x13', '-geometry', f'{COLS}x{ROWS}', '-u8', *args,
                        '-e', sys.executable, os.path.abspath(__file__), '--play', src, prn, out],
                       env=dict(os.environ, LANG='C.UTF-8'), check=True)


main()

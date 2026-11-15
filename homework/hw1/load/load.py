import argparse
import datetime
import time
import signal
import sys
from collections import Counter

import requests


def rate_limit(count, duration, f, *args, **kwargs):
    interval = duration / count

    while True:
        time.sleep(interval)

        f(*args, **kwargs)

def update_metrics(resp, err):
    if resp is not None:
        stats['total'] += 1
        if 200 <= resp.status_code < 300:
            stats['ok'] += 1
        else:
            stats['errors'][resp.status_code] += 1
    elif err is not None:
        stats['total'] += 1
        stats['errors'][type(err).__name__] += 1

def send_request(URL):
    print(datetime.datetime.now(), 'GET', URL, end='')

    try:
        resp = requests.get(URL, timeout=3)
    except Exception as e:
        update_metrics(None, e)
        print(' ', 'ERROR', type(e).__name__, e)
    else:
        update_metrics(resp, None)
        print(' ', resp.status_code, resp.content)

stats = {
    'total': 0,
    'ok': 0,
    'errors': Counter(),
}

def print_summary():
    total = stats['total']
    if total == 0:
        print('\nЗапросы не отправлялись')
        return

    print(f'Всего запросов:  {total}')
    print(f"Успешно: {stats['ok']} ({stats['ok'] / total * 100:.2f}%)")

    
    if stats['errors']:
        print('Ошибки по типам:')
        for reason, n in sorted(stats['errors'].items()):
            print(f'  {reason}: {n} ({n / total * 100:.2f}%)')

    failed = total - stats['ok']
    if failed:
        print(f'Всего ошибок: {failed} ({failed / total * 100:.2f}%)')
    else:
        print('Ошибок нет')

def handle_sigint(signum, frame):
    print_summary()
    sys.exit(0)

def parse_args():
    parser = argparse.ArgumentParser()
    parser.add_argument('URL', type=str, help='full URL to send requests to')
    parser.add_argument('-c', '--count', help='requests per second', type=int, default=10)

    return parser.parse_args()

def main():
    args = parse_args()

    signal.signal(signal.SIGINT, handle_sigint)

    url = args.URL
    count = args.count

    try:
        rate_limit(count, 1, send_request, url)
    except KeyboardInterrupt:
        handle_sigint(None, None)


if __name__ == '__main__':
    main()

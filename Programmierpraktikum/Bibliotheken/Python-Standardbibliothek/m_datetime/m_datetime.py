# A1
import datetime as dt


# A2
print("aktuelle Zeit:", dt.datetime.now())


# A3
time1 = dt.datetime(2024, 12, 1, 13, 9)


# A4
formatted_time = time1.strftime("%A, der %d. %B %Y, %H:%M Uhr")
print("\nformatierte Zeit:", formatted_time)


# A5
date_str = "2024-12-15##13:09:44"
parsed_time = dt.datetime.strptime(date_str, "%Y-%m-%d##%H:%M:%S")
print("\ngeparste Zeit:", parsed_time)



# A6
from zoneinfo import ZoneInfo
berlin_time = parsed_time.replace(tzinfo=ZoneInfo("Europe/Berlin"))
print("\nBerliner Zeit:", berlin_time)


# A7
caracas_time = parsed_time.replace(tzinfo=ZoneInfo("America/Caracas"))


# A8
utc_offset_caracas = caracas_time.utcoffset()
utc_offset_berlin = berlin_time.utcoffset()

print("\nUTC-Abstand Caracas:", utc_offset_caracas)
print("UTC-Abstand Berlin:", utc_offset_berlin)


# A9
diff = caracas_time - utc_offset_caracas
carcas_utc = diff.replace(tzinfo=dt.timezone.utc)
print("\nCaracas-nach-UTC:", carcas_utc)


# A10
add_time = carcas_utc + dt.timedelta(days=1024, minutes=512)
print("\n+1024d+512m:", add_time)


# A11
logs = [
  ('2024-01-01##10:11:14', 1, 'start'),
  ('2024-01-02##03:01:01', 2, 'start'),
  ('2024-01-03##00:11:15', 1, 'end'),
  ('2024-01-03##03:02:02', 2, 'end')
]

def time_average(logs: list[tuple[str,int,str]]) -> dt.timedelta:
    start = {}
    diffs = []

    # convert strings and calculate difference
    for timestamp, eventnumber, flag in logs:
        parsed_time = dt.datetime.strptime(timestamp, "%Y-%m-%d##%H:%M:%S")
        if flag == 'start':
            start[eventnumber] = parsed_time
        elif flag == 'end':
            diffs.append(parsed_time - start[eventnumber])

    # calculate average
    total_diff = sum(diffs, dt.timedelta(0))
    avg_diff = total_diff / len(diffs)
    return avg_diff


# A12
avg_times = time_average(logs)
print("\ndurchschnittliche Ausführungszeit:", avg_times)
# GoHoroscope

A bit of astrology in terminal with Go.

Prints Ascendant, Houses, Zodiac signs, Aspects, Positions, Solar and Lunar eclipses,
Retrograde movements, and the New Moon and Full Moon times of the year.

For an HTTP server with charts check [GoHoroscopeChart](https://github.com/chew-z/GoHoroscopeChart)

## Installation

```text
- git clone https://github.com/chew-z/GoHoroscope.git
- task tidy       # creates go.sum, which is not tracked
- task build      # or: task install, to put horoscope in ~/.local/bin
```

This project is using Swiss Ephemeris with [swephgo](https://github.com/mshafiee/swephgo) as a wrapper.
You will also need the Swiss Ephemeris library.
The project is built and tested with version 3.02.00,
which has the ephemeris for the years 1200 to 2400 built in.

Get the source from the [Swiss Ephemeris 3 repository](https://github.com/aloistr/swisseph3).
On macOS the makefile cannot link the shared library; [docs/STATUS.md](docs/STATUS.md) has the command.
After compiling the library, copy the libswe.so file to /usr/local/lib/

```sh
cp libswe.so /usr/local/lib/
```

The build needs Go 1.27, [Task](https://taskfile.dev) and cgo.
Set `LIBSWE_LIBDIR` in `Taskfile.yml` to the folder that holds `libswe.so`; the linker looks there.

Dates outside 1200 to 2400 need the `sepl*.se3` files from the `ephe` folder of that repository,
in the folder `SWISSPATH` names.

Finally you will need some shell variables
(timezone, geographical position, and optionally `SWISSPATH`, the folder with ephemeris files)

```sh
export CITY="Europe/London"
export LATITUDE="51.5072"
export LONGITUDE="-0.1276"
export HOUSE_SYSTEM="Placidus"
export SWISSPATH="/usr/local/share/sweph/ephe"
```

or put variables in `.env` file looking like `.env.example`

## Usage

Each command takes an optional date; without one it uses the current time.
Dates are read, and times printed, in the `CITY` timezone.
The short forms are `-h`, `-e`, `-r`, `-m` and `-a`.
A date with a time in it must be quoted.

The exit status is 0 on success, 1 when a computation fails (a date outside the ephemeris, for example)
and 2 when the command line or a setting is wrong.
On a failure the reason goes to standard error and no table is printed.

The samples below were made with the settings above for `"2027-01-01 12:00"`.

```text
horoscope --horoscope [date]

01 Jan 27 12:00 GMT - lat: 51.51, lon: -0.13
Ascendant: 25.02 MC: 279.92, House system: Placidus

+-------+----------+-------+-------------+
| House | Position | Cusp  | Sign        |
+-------+----------+-------+-------------+
| I     | 25.02    | 25.02 | Aries       |
| II    | 61.57    | 1.57  | Gemini      |
| III   | 82.35    | 22.35 | Gemini      |
| IV    | 99.92    | 9.92  | Cancer      |
| V     | 119.41   | 29.41 | Cancer      |
| VI    | 148.20   | 28.20 | Leo         |
| VII   | 205.02   | 25.02 | Libra       |
| VIII  | 241.57   | 1.57  | Sagittarius |
| IX    | 262.35   | 22.35 | Sagittarius |
| X     | 279.92   | 9.92  | Capricorn   |
| XI    | 299.41   | 29.41 | Capricorn   |
| XII   | 328.20   | 28.20 | Aquarius    |
+-------+----------+-------+-------------+

+---------+----------+-------+-----------+----------------------------------+
| Planet  | Position | House | Sign      | Aspects                          |
+---------+----------+-------+-----------+----------------------------------+
| Sun     | 280.83   | X     | Capricorn |
|         |          |       |           | Conjunction Mercury in Capricorn |
|         |          |       |           | Trine Mars in Virgo              |
|         |          |       |           | Square Saturn in Aries           |
| Moon    | 210.91   | VII   | Scorpio   |
|         |          |       |           | Quincunx Uranus in Gemini        |
|         |          |       |           | Quincunx Neptune in Aries        |
|         |          |       |           | Square Pluto in Aquarius         |
| Mercury | 280.70   | X     | Capricorn |
|         |          |       |           | Trine Mars in Virgo              |
|         |          |       |           | Square Saturn in Aries           |
| Venus   | 233.99   | VII   | Scorpio   |
|         |          |       |           | Square Jupiter in Leo            |
|         |          |       |           | Opposition Uranus in Gemini      |
|         |          |       |           | Trine Neptune in Aries           |
| Mars    | 159.93   | VI    | Virgo     |
|         |          |       |           | Quincunx Saturn in Aries         |
| Jupiter | 146.41   | V     | Leo       |
|         |          |       |           | Square Uranus in Gemini          |
| Saturn  | 8.35     | XII   | Aries     |
|         |          |       |           | Conjunction Neptune in Aries     |
|         |          |       |           | Sextile Pluto in Aquarius        |
| Uranus  | 62.29    | II    | Gemini    |
|         |          |       |           | Sextile Neptune in Aries         |
|         |          |       |           | Trine Pluto in Aquarius          |
| Neptune | 1.72     | XII   | Aries     |
|         |          |       |           | Sextile Pluto in Aquarius        |
| Pluto   | 304.37   | XI    | Aquarius  |
+---------+----------+-------+-----------+----------------------------------+

```

```text
horoscope --eclipse [date]

+-------------------------------+
| Lunar Eclipse                 |
+-------------------------------+
| 2027-02-20 23:12:00 +0000 GMT |
| 2027-07-18 17:03:00 +0100 BST |
| 2027-08-17 08:13:00 +0100 BST |
| 2028-01-12 04:13:00 +0000 GMT |
+-------------------------------+

+-------------------------------+
| Solar Eclipse                 |
+-------------------------------+
| 2027-02-06 15:59:00 +0000 GMT |
| 2027-08-02 11:06:00 +0100 BST |
| 2028-01-26 15:07:00 +0000 GMT |
+-------------------------------+

```

```text
horoscope --retrograde [date]

+---------+---------------------+---------------------+
| Planet  | Starts              | Ends                |
+---------+---------------------+---------------------+
| Mercury | 09 Feb 27 17:36 GMT | 03 Mar 27 12:32 GMT |
| Mercury | 10 Jun 27 19:15 BST | 04 Jul 27 20:39 BST |
| Mercury | 07 Oct 27 15:37 BST | 28 Oct 27 15:11 BST |
| Mars    | 10 Jan 27 12:59 GMT | 01 Apr 27 15:08 BST |
| Jupiter | 01 Jan 27 12:00 GMT | 13 Apr 27 03:11 BST |
| Saturn  | 09 Aug 27 19:06 BST | 24 Dec 27 02:47 GMT |
| Uranus  | 01 Jan 27 12:00 GMT | 08 Feb 27 12:30 GMT |
| Uranus  | 15 Sep 27 10:09 BST | 12 Feb 28 23:49 GMT |
| Neptune | 09 Jul 27 23:41 BST | 15 Dec 27 09:07 GMT |
| Pluto   | 08 May 27 13:56 BST | 18 Oct 27 04:50 BST |
+---------+---------------------+---------------------+

```

```text
horoscope --moon [date]

+---------------------+-----+---------------------+-----+
| New Moon            |     | Full Moon           |     |
+---------------------+-----+---------------------+-----+
| 07 Jan 27 20:56 GMT | 🌑  | 22 Jan 27 12:33 GMT | 🌕  |
| 06 Feb 27 16:00 GMT | 🌑  | 20 Feb 27 23:13 GMT | 🌕  |
| 08 Mar 27 09:03 GMT | 🌑  | 22 Mar 27 10:16 GMT | 🌕  |
| 07 Apr 27 00:26 BST | 🌑  | 20 Apr 27 23:11 BST | 🌕  |
| 06 May 27 11:58 BST | 🌑  | 20 May 27 12:13 BST | 🌕  |
| 04 Jun 27 21:03 BST | 🌑  | 19 Jun 27 02:17 BST | 🌕  |
| 04 Jul 27 04:24 BST | 🌑  | 18 Jul 27 17:03 BST | 🌕  |
| 02 Aug 27 11:07 BST | 🌑  | 17 Aug 27 08:14 BST | 🌕  |
| 31 Aug 27 18:20 BST | 🌑  | 15 Sep 27 23:31 BST | 🌕  |
| 30 Sep 27 03:12 BST | 🌑  | 15 Oct 27 14:31 BST | 🌕  |
| 29 Oct 27 14:35 BST | 🌑  | 14 Nov 27 03:40 GMT | 🌕  |
| 28 Nov 27 03:51 GMT | 🌑  | 13 Dec 27 16:36 GMT | 🌕  |
| 27 Dec 27 20:39 GMT | 🌑  | 12 Jan 28 04:13 GMT | 🌕  |
+---------------------+-----+---------------------+-----+

```

```text
horoscope --almanac [date]

+---------------------+-----+---------------------+-----+
| New Moon            |     | Full Moon           |     |
+---------------------+-----+---------------------+-----+
| 07 Jan 27 20:24 GMT | 🌑  | 22 Jan 27 12:17 GMT | 🌕  |
| 06 Feb 27 15:56 GMT | 🌑  | 20 Feb 27 23:24 GMT | 🌕  |
| 08 Mar 27 09:29 GMT | 🌑  | 22 Mar 27 10:44 GMT | 🌕  |
| 07 Apr 27 00:51 BST | 🌑  | 20 Apr 27 23:27 BST | 🌕  |
| 06 May 27 11:59 BST | 🌑  | 20 May 27 11:59 BST | 🌕  |
| 04 Jun 27 20:40 BST | 🌑  | 19 Jun 27 01:44 BST | 🌕  |
| 04 Jul 27 04:02 BST | 🌑  | 18 Jul 27 16:45 BST | 🌕  |
| 02 Aug 27 11:05 BST | 🌑  | 17 Aug 27 08:29 BST | 🌕  |
| 31 Aug 27 18:41 BST | 🌑  | 16 Sep 27 00:04 BST | 🌕  |
| 30 Sep 27 03:36 BST | 🌑  | 15 Oct 27 14:47 BST | 🌕  |
| 29 Oct 27 14:37 BST | 🌑  | 14 Nov 27 03:26 GMT | 🌕  |
| 28 Nov 27 03:24 GMT | 🌑  | 13 Dec 27 16:09 GMT | 🌕  |
| 27 Dec 27 20:12 GMT | 🌑  | 12 Jan 28 04:03 GMT | 🌕  |
+---------------------+-----+---------------------+-----+

```

`--moon` and `--almanac` print the same new and full moons, timed by two definitions.
`--moon` gives the moments when the lit part of the Moon's disc is smallest and largest;
a solar or lunar eclipse is at its maximum close to that moment.
`--almanac` gives the moments when the Moon's longitude equals the Sun's or lies opposite it,
which is what a published moon calendar prints.
The two can differ by up to about 35 minutes.

## Interpretation

As for interpretation of various aspects etc.
I find [Astrology King](https://astrologyking.com/) quite informative.

[Aspects](https://astrologyking.com/aspects/)

[Transits](https://astrologyking.com/transits/)

[Retrograde planets](https://astrologyking.com/retrograde/)

[Moon phases](https://astrologyking.com/moon-phases/)

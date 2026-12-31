# GoHoroscope

A bit of astrology in terminal with Go.

Prints Ascendant, Houses, Zodiac signs, Aspects, Positions, Solar and Lunar eclipses,
Retrograde movements, nearest New Moon and Full Moon time and date.

For an HTTP server with charts check [GoHoroscopeChart](https://github.com/chew-z/GoHoroscopeChart)

## Installation

```text
- git clone https://github.com/chew-z/GoHoroscope.git
- task build      # or: task install, to put horoscope in ~/.local/bin
```

This project is using Swiss Ephemeris with [swephgo](https://github.com/mshafiee/swephgo) as a wrapper.
You will also need the Swiss Ephemeris library and ephemeris files.

Download the [Swiss Ephemeris Library](https://www.astro.com/ftp/swisseph/).
After compiling the library, copy the libswe.so file to /usr/local/lib/

```sh
cp libswe.so /usr/local/lib/
```

[Download some ephemeris files](https://www.astro.com/ftp/swisseph/ephe/) and put them in a designated folder.
_sepl_18.se1_ is a good place to start.

Finally you will need some shell variables
(timezone, geographical position, location of Swiss Ephemeris files on your system)

```sh
export CITY="Europe/London"
export LATITUDE="51.5072"
export LONGITUDE="0.1276"
export HOUSE_SYSTEM="Placidus"
export SWISSPATH="/usr/local/share/sweph/ephe"
```

or put variables in `.env` file looking like `.env.example`

## Usage

```text
horoscope --horoscope [date]

20 Apr 22 10:48 CEST - lat: 52.43, lon: 20.89
Ascendant: 139.43 MC: 33.71, House system: Placidus

+-------+----------+-------+-------------+
| House | Position | Cusp  | Sign        |
+-------+----------+-------+-------------+
| I     | 139.43   | 19.43 | Leo         |
| II    | 157.49   | 7.49  | Virgo       |
| III   | 181.35   | 1.35  | Libra       |
| IV    | 213.71   | 3.71  | Scorpio     |
| V     | 253.68   | 13.68 | Sagittarius |
| VI    | 290.72   | 20.72 | Capricorn   |
| VII   | 319.43   | 19.43 | Aquarius    |
| VIII  | 337.49   | 7.49  | Pisces      |
| IX    | 1.35     | 1.35  | Aries       |
| X     | 33.71    | 3.71  | Taurus      |
| XI    | 73.68    | 13.68 | Gemini      |
| XII   | 110.72   | 20.72 | Cancer      |
+-------+----------+-------+-------------+

+---------+----------+-------+-------------+--------------------------------+
| Planet  | Position | House | Sign        | Aspects                        |
+---------+----------+-------+-------------+--------------------------------+
| Sun     | 30.34    | IX    | Taurus      |
|         |          |       |             | Sextile Mars in Pisces         |
|         |          |       |             | Square Pluto in Capricorn      |
| Moon    | 259.69   | V     | Sagittarius |
|         |          |       |             | Square Venus in Pisces         |
|         |          |       |             | Sextile Saturn in Aquarius     |
|         |          |       |             | Square Neptune in Pisces       |
| Mercury | 47.68    | X     | Taurus      |
|         |          |       |             | Sextile Venus in Pisces        |
|         |          |       |             | Square Saturn in Aquarius      |
|         |          |       |             | Conjunction Uranus in Taurus   |
| Venus   | 346.21   | I     | Pisces      |
|         |          |       |             | Conjunction Jupiter in Pisces  |
|         |          |       |             | Sextile Uranus in Taurus       |
|         |          |       |             | Conjunction Neptune in Pisces  |
| Mars    | 334.02   | VII   | Pisces      |
| Jupiter | 355.73   | I     | Pisces      |
|         |          |       |             | Conjunction Neptune in Pisces  |
|         |          |       |             | Sextile Pluto in Capricorn     |
| Saturn  | 323.61   | VII   | Aquarius    |
|         |          |       |             | Semi-sextile Neptune in Pisces |
| Uranus  | 43.94    | X     | Taurus      |
| Neptune | 354.24   | I     | Pisces      |
| Pluto   | 298.58   | VI    | Capricorn   |
+---------+----------+-------+-------------+--------------------------------+

```

```text
horoscope --eclipse [date]

+--------------------------------+
| Lunar Eclipse                  |
+--------------------------------+
| 2022-05-16 06:11:00 +0200 CEST |
| 2022-11-08 11:59:00 +0100 CET  |
| 2023-05-05 19:23:00 +0200 CEST |
+--------------------------------+

+--------------------------------+
| Solar Eclipse                  |
+--------------------------------+
| 2022-04-30 22:41:00 +0200 CEST |
| 2022-10-25 13:00:00 +0200 CEST |
| 2023-04-20 06:16:00 +0200 CEST |
+--------------------------------+

```

```text
horoscope --retrograde [date]

+---------+----------------------+----------------------+
| Planet  | Starts               | Ends                 |
+---------+----------------------+----------------------+
| Mercury | 10 May 22 13:49 CEST | 03 Jun 22 09:57 CEST |
| Mercury | 10 Sep 22 05:27 CEST | 02 Oct 22 11:07 CEST |
| Mercury | 29 Dec 22 10:24 CET  | 18 Jan 23 14:13 CET  |
| Mars    | 30 Oct 22 14:25 CET  | 12 Jan 23 21:53 CET  |
| Jupiter | 28 Jul 22 22:38 CEST | 24 Nov 22 00:02 CET  |
| Saturn  | 04 Jun 22 23:46 CEST | 23 Oct 22 06:06 CEST |
| Uranus  | 24 Aug 22 15:53 CEST | 22 Jan 23 23:56 CET  |
| Neptune | 28 Jun 22 09:53 CEST | 04 Dec 22 01:12 CET  |
| Pluto   | 29 Apr 22 20:33 CEST | 09 Oct 22 00:02 CEST |
+---------+----------------------+----------------------+

```

```text
horoscope --moon [date]

+----------------------+-----+----------------------+-----+
| New Moon             |     | Full Moon            |     |
+----------------------+-----+----------------------+-----+
| 07 Jan 27 21:56 CET  | 🌑  | 22 Jan 27 13:33 CET  | 🌕  |
| 06 Feb 27 17:00 CET  | 🌑  | 21 Feb 27 00:13 CET  | 🌕  |
| 08 Mar 27 10:03 CET  | 🌑  | 22 Mar 27 11:16 CET  | 🌕  |
| 07 Apr 27 01:26 CEST | 🌑  | 21 Apr 27 00:12 CEST | 🌕  |
| 06 May 27 12:58 CEST | 🌑  | 20 May 27 13:13 CEST | 🌕  |
| 04 Jun 27 22:03 CEST | 🌑  | 19 Jun 27 03:17 CEST | 🌕  |
| 04 Jul 27 05:24 CEST | 🌑  | 18 Jul 27 18:03 CEST | 🌕  |
| 02 Aug 27 12:07 CEST | 🌑  | 17 Aug 27 09:14 CEST | 🌕  |
| 31 Aug 27 19:20 CEST | 🌑  | 16 Sep 27 00:31 CEST | 🌕  |
| 30 Sep 27 04:12 CEST | 🌑  | 15 Oct 27 15:31 CEST | 🌕  |
| 29 Oct 27 15:36 CEST | 🌑  | 14 Nov 27 04:40 CET  | 🌕  |
| 28 Nov 27 04:51 CET  | 🌑  | 13 Dec 27 17:36 CET  | 🌕  |
| 27 Dec 27 21:39 CET  | 🌑  | 12 Jan 28 05:13 CET  | 🌕  |
+----------------------+-----+----------------------+-----+

```

## Interpretation

As for interpretation of various aspects etc.
I find [Astrology King](https://astrologyking.com/) quite informative.

[Aspects](https://astrologyking.com/aspects/)

[Transits](https://astrologyking.com/transits/)

[Retrograde planets](https://astrologyking.com/retrograde/)

[Moon phases](https://astrologyking.com/2022-moon-phases-calendar/)

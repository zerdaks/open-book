#!/usr/bin/env bash
# Download one of these works into tmp/works, by its URL.
set -e # stop at the first command that fails

works=(
  https://www.gutenberg.org/cache/epub/26/pg26.txt       # Paradise Lost
  https://www.gutenberg.org/cache/epub/16878/pg16878.txt # Observations upon the Prophecies
  https://www.gutenberg.org/cache/epub/45304/pg45304.txt # City of God, volume 1
  https://www.gutenberg.org/cache/epub/45305/pg45305.txt # City of God, volume 2
  https://www.gutenberg.org/cache/epub/3434/pg3434.txt   # Quran
  https://www.gutenberg.org/cache/epub/17611/pg17611.txt # Summa Theologica, part 1
  https://www.gutenberg.org/cache/epub/17897/pg17897.txt # Summa Theologica, part 1 of part 2
  https://www.gutenberg.org/cache/epub/18755/pg18755.txt # Summa Theologica, part 2 of part 2
  https://www.gutenberg.org/cache/epub/19950/pg19950.txt # Summa Theologica, part 3
  https://www.gutenberg.org/cache/epub/9914/pg9914.txt   # Enuma Elish
  https://www.gutenberg.org/cache/epub/77935/pg77935.txt # Book of Enoch
  https://archive.org/download/neweditionbabyl13taubgoog/neweditionbabyl13taubgoog_djvu.txt   # Talmud: Sanhedrin
  https://archive.org/download/neweditionofbaby06rodk/neweditionofbaby06rodk_djvu.txt         # Talmud: Chagigah
  https://archive.org/download/worksofdionysius00pseu/worksofdionysius00pseu_djvu.txt         # Pseudo-Dionysius
  https://archive.org/download/b2487839x/b2487839x_djvu.txt                                   # Corpus Hermeticum
  https://archive.org/download/bookofjubileesor00char/bookofjubileesor00char_djvu.txt         # Jubilees
  https://archive.org/download/zohar0001harr/zohar0001harr_djvu.txt                           # Zohar, volume 1
  https://archive.org/download/discussionsargum00newmrich/discussionsargum00newmrich_djvu.txt # Discussions and Arguments
)

for work in "${works[@]}"; do
  if [[ $work == "$1" ]]; then
    mkdir -p tmp/works
    cd tmp/works
    if [[ ! -f $(basename "$work") ]]; then
      curl -fsSL --remove-on-error -O "$work"
    fi
    exit
  fi
done

echo "not in the list: $1"
exit 1

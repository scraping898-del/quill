# quill

Quill is a small command line tool that counts the lines, words and characters in a text file. Fenwick Press runs it over every manuscript chapter before it goes to the copy editor.

Until now the editors built it by hand on whoever's laptop was nearest, and last month a Windows editor ran a binary that a colleague had built from a half-finished branch. From now on a release on GitHub should carry the real binaries for Linux, Mac and Windows, built from the tagged code, with a checksum file so anyone can confirm they got the right file. The tool reports the release tag it was built from when run with `--version`.

#Install
Download the file for your system from the latest release, then run it with a text file:
quill chapter1.txt

# Added the tests before build and published a second release, v1.0.1, and the run attached the four files again. 

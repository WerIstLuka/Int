#!/bin/bash

# TODO: make a better build system
#       standalone build system applications
#       kinda like nob.h but written in bash, python, or go
#       should come with default functions for 99% of builds
#       should allow for custom functions for the remaining 1%
#       better testing

pkgversion=$(cat int.go | grep "^var version string" | grep -Po '(?<=").+(?=")')

command -v go >/dev/null 2>&1 || { echo >&2 "Go is not installed, exiting"; exit 1; }

echo "building version" $pkgversion

go build

#check if build failed
if [ "$?" != "0" ]; then
	echo "error building, exiting"
	exit 1
fi

failed_tests=0
echo "----------testing----------"
test_int () {
	OUT=$("./int" $1 2> /dev/null)
	ERR=$("./int" $1 2>&1 >/dev/null)
	if [ "$OUT" == "$2" ] && [ "$ERR" == "$3" ]; then
		echo "passed"
	else
		echo "----------failed-----------"
		echo "input: $1"
		echo "expected output: $2"
		echo "actual output:   $OUT"
		echo "expected error:  $3"
		echo "actual error:    $ERR"
		(( failed_tests ++ ))
		echo "--------end failed---------"
	fi
}

test_int_pipe () {
	if [ $(echo $1 | ./int $2) == "$3" ]; then
		echo "passed"
	else
		echo "----------failed-----------"
		echo "input: $1 | $2"
		echo "expected output: $3"
		echo "actual output: $(echo $1 | ./int $2)"
		let failed_tests+=1
	fi
}

test_int -v $pkgversion ""
test_int 0b101 5 ""
test_int 0x20 32 ""
test_int "a -x" 10 ""
test_int "2 -b" "" "[ERROR] Number 2 is not valid for base 2"
test_int "10 -B7" 7 ""
test_int "10 -Ob" 1010 ""
test_int "-O7 10" 13 ""
test_int "-B63 10" "" "[ERROR] Invalid base: 63"
test_int "-x A" 10 ""
test_int "a" "" "[ERROR] Number a is not valid for base 10"
test_int "0xA -l" "" "[ERROR] Number A is not valid for base 16"
test_int "12 -Ox --long" "c" ""
test_int "1.5" "" "[ERROR] Illegal character: ."
test_int "5 50 -a" $'05\n50' ""
test_int "5 -Ob -a8" "00000101" ""
test_int "0xFF -Ob -a5" "0011111111" ""
test_int "0xFF -Ob -a4 -s" "1111 1111" ""
test_int "0xFF 0b101 -Ob -a4 -s" $'1111 1111\n0000 0101' ""
test_int "oxa" "" "[ERROR] Number oxa is not valid for base 10"
test_int "5 -w3" "005" ""
test_int "5 -w4 -a2 -s" "00 05" ""
test_int "500 -w2" "" "[ERROR] output can't fit into desired width"
test_int "-w-2" "" "[ERROR] Width can't be 0 or less"
test_int_pipe 0b101 ""  5
test_int_pipe "-x 10" "" 16
test_int_pipe "-x -Ob" "20" 100000

if [ "$failed_tests" != "0" ]; then
	echo "$failed_tests tests failed, exiting"
	exit 1
fi

if [ "$1" == "-dev" ]; then
	exit 1
fi

#build releases
if [ -d "build" ]; then
	rm -rf "build"
fi

mkdir "build"

echo "----------building---------"
build_release () {
	echo "building for $1 $2"
	env GOOS=$1 GOARCH=$2 go build -o build/$1-$2
}
build_release linux amd64
build_release linux arm64
build_release linux riscv64
build_release freebsd amd64
build_release freebsd arm64
build_release openbsd amd64
build_release openbsd arm64
build_release windows amd64
build_release windows arm64
build_release darwin amd64
build_release darwin arm64

command -v dpkg-deb >/dev/null 2>&1 || { echo >&2 "dpkg-deb is not installed, skipping debian packages"; exit 0; }

echo "------------dpkg-----------"

echo "building debian packages"
pushd build >> /dev/null

make_debian_package () {
	installsize=$(du -ks "linux-$1"|cut -f 1)
	mkdir -p int_$1/{DEBIAN,usr/bin}
	cp ../control "int_$1/DEBIAN"
	sed -i -e "s/pkgver/${pkgversion}/g" "int_$1/DEBIAN/control"
	sed -i -e "s/pkgarch/$1/g" "int_$1/DEBIAN/control"
	sed -i -e "s/pkgsize/$installsize/g" "int_$1/DEBIAN/control"
	cp linux-$1 "int_$1/usr/bin/int"
	chmod -w "int_$1/usr/bin/int"
	chmod +x "int_$1/usr/bin/int"
	dpkg-deb --root-owner-group --build "int_$1"
	rm -rf "int_$1"
}

make_debian_package amd64
make_debian_package arm64
make_debian_package riscv64

popd >> /dev/null

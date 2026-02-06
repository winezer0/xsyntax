<?php

include_once "lib.php";

function add($a, $b) {
    if ($a < 0) {
        return $b;
    }
    return $a + $b;
}

function formatName($name) {
    return strtoupper(trim($name));
}

$x = 10;
$y = 20;
$globalCount = 1;
$result = add($x, $y);
if ($globalCount > 0) {
    echo formatName("user") . $result;
}

?>

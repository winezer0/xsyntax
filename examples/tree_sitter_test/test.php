<?php
namespace Test;

class TestClass {
    private $privateVar;
    protected $protectedVar;
    public $publicVar = "测试值";
    
    public function __construct($param1, $param2 = null) {
        $this->privateVar = $param1;
        $this->protectedVar = $param2;
    }
    
    public function testMethod($arg) {
        $localVar = "本地变量";
        return $this->privateVar . $arg . $localVar;
    }
    
    private function privateMethod() {
        return $this->protectedVar;
    }
}

function globalFunction($param) {
    $globalVar = "全局变量";
    return $globalVar . $param;
}

$outsideVar = "外部变量";
define("TEST_CONSTANT", "测试常量");
?>
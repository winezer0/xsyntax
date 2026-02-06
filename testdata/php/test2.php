<?php

class User {
    private $name;
    private $age;
    private static $total = 0;

    public function __construct($name) {
        $this->name = $name;
        $this->age = 0;
        self::$total++;
    }

    public function getName() {
        return $this->name;
    }

    public function setAge($age) {
        if ($age < 0) {
            $this->age = 0;
            return;
        }
        $this->age = $age;
    }

    public static function getTotal() {
        return self::$total;
    }
}

$user = new User("Alice");
$user->setAge(1);
$total = User::getTotal();
echo $user->getName() . $total;

?>

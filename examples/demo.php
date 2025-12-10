<?php
namespace App\Services;

use App\Models\Product;
use App\Repositories\ProductRepository;

/**
 * 产品服务类
 */
class ProductService {
    private $repository;
    private $taxRate = 0.17;
    
    /**
     * 构造函数
     */
    public function __construct(ProductRepository $repository) {
        $this->repository = $repository;
    }
    
    /**
     * 获取产品列表
     * @param int $limit 限制数量
     * @return array 产品列表
     */
    public function getProducts($limit = 10) {
        return $this->repository->findAll($limit);
    }
    
    /**
     * 获取产品详情
     * @param int $id 产品ID
     * @return Product|null 产品对象
     */
    public function getProductById($id) {
        return $this->repository->findById($id);
    }
    
    /**
     * 创建新产品
     * @param array $data 产品数据
     * @return Product 新创建的产品
     */
    public function createProduct($data) {
        // 数据验证
        if (empty($data['name']) || empty($data['price'])) {
            throw new \InvalidArgumentException('产品名称和价格不能为空');
        }
        
        // 创建产品
        return $this->repository->create($data);
    }
    
    /**
     * 计算产品价格（含税）
     * @param float $price 原价
     * @return float 含税价格
     */
    public function calculatePriceWithTax($price) {
        return $price * (1 + $this->taxRate);
    }
}
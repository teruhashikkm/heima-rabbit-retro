
<script setup lang="ts">
import {ref} from 'vue'

</script>

<template>
<div class="app-footer">
    <div class="top-area">
        <dl>
          <dt>客户服务</dt>
          <dd><i class="iconfont icon-kefu"></i> 在线客服</dd>
          <dd><i class="iconfont icon-question"></i> 问题反馈</dd>
        </dl>
        <dl>
          <dt>关注我们</dt>
          <dd><i class="iconfont icon-weixin"></i> 公众号</dd>
          <dd><i class="iconfont icon-weibo"></i> 微博</dd>
        </dl>
        <dl>
          <dt>下载APP</dt>
          <dd class="qrcode"><img src="@/assets/images/qrcode.jpg" /></dd>
          <dd class="download">
            <span>扫描二维码</span>
            <span>立马下载APP</span>
            <el-button type="primary">下载页面</el-button>
          </dd>
        </dl>
        <dl>
          <dt>服务热线</dt>
          <dd class="hotline">400-0000-000 <small>周一至周日 8:00-18:00</small></dd>
        </dl>
    </div>
    <div class="mid-area">
        <div class="container">
            <div class="slogan">
                <i class="iconfont icon-footer01"></i>
                <span>价格亲民</span>
            </div>
            <div class="slogan">
                <i class="iconfont icon-footer02"></i>
                <span>物流快捷</span>
            </div>
            <div class="slogan">
                <i class="iconfont icon-footer03"></i>
                <span>品质新鲜</span>
            </div>
        </div>
    </div>
    <div class="bot-area">
        <p>
            <RouterLink to="/">关于我们</RouterLink>
            <RouterLink to="/">帮助中心</RouterLink>
            <RouterLink to="/">售后服务</RouterLink>
            <RouterLink to="/">配送与验收</RouterLink>
            <RouterLink to="/">商务合作</RouterLink>
            <RouterLink to="/">搜索推荐</RouterLink>
            <RouterLink to="/">友情链接</RouterLink>
        </p>
        <p>CopyRight © 小兔鲜儿</p>
    </div>
</div>
</template>

<style scoped lang="scss">
.app-footer {
    display: flex;
    flex-direction: column;
    background-color: #f5f5f5;
    padding-top: 20px;
    .top-area {
        display: flex;
        background-color: #fff;
        
        dl {
            flex: 1;
            height: 190px;
            text-align: center;
            padding: 0 72px;
            border-right: 1px solid #f2f2f2;
            color: #999;
            display: grid;
            grid-template-columns: repeat(2, 92px);
            gap: 10px;

            &:last-child {
                border-right: none;
                padding-right: 0;
            }

            dt {
                grid-column: 1 / -1;
            }
            dd {
                display: flex;
                flex-direction: column;
                align-items: center;
                border: 1px solid #ededed;
                gap: 10px;
                align-self: start;
                .iconfont {
                    font-size: 36px;
                    display: block;
                    color: #666;
                }
                &:hover {
                    .iconfont {
                        color: $xtxColor;
                    }
                }
                .qrcode {
                    width: 92px;
                    height: 92px;
                    padding: 7px;
                    border: 1px solid #ededed;
                }
                
            }
            .download {
                border: none;
            }
            .hotline {
                grid-column: 1 / -1;
                padding-top: 20px;
                font-size: 22px;
                color: #666;
                width: auto;
                height: auto;
                border: none;
                small {
                    display: block;
                    font-size: 15px;
                    color: #999;
                }
            }

        }
    }
    .mid-area{
        padding: 60px 100px;
        background-color: #333;
        border-bottom: 1px solid #434343;
        .container {
            display: flex;
            justify-content: space-between;
            .slogan {
                display: flex;
                height: 58px;
                line-height: 58px;
                gap: 10px;
                i {
                    font-size: 50px;
                    vertical-align: middle;
                    font-weight: 100;
                    color: #fff;
                }
                span {
                    vertical-align: middle;
                    color: #fff;
                    text-shadow: 0 0 1px #333;
                    font-size: 28px;
                }
            }
        }
    }
    .bot-area {
        display: flex;
        flex-direction: column;
        background-color: #333;
        padding-top: 40px;
        padding-bottom: 20px;
        gap: 20px;
        p {
            display: flex;
            justify-content: center;
            line-height: 1;
            color: #999;
            a {
                    color: #999;
                    &:not(:first-child)::before {
                    content:'';
                    margin-inline: 10px;
                    display: inline-block;
                    height: 12px;
                    border-left: 1px solid #666;
                }
            }
        }
    }
}
</style>
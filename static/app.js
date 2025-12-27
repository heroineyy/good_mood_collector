const API_BASE = '/api';

// 页面加载时初始化
document.addEventListener('DOMContentLoaded', () => {
    loadStats();
    loadItems();
    loadCategories();
    loadBadges();
    loadHeatmap();
});

// 加载统计信息
async function loadStats() {
    try {
        const response = await fetch(`${API_BASE}/stats`);
        const stats = await response.json();
        
        document.getElementById('totalItems').textContent = stats.total_items || 0;
        document.getElementById('totalPoints').textContent = stats.total_points || 0;
        document.getElementById('streakDays').textContent = stats.streak_days || 0;
    } catch (error) {
        console.error('加载统计失败:', error);
    }
}

// 加载美好事物列表
async function loadItems(category = '') {
    try {
        const url = category ? `${API_BASE}/items?category=${encodeURIComponent(category)}` : `${API_BASE}/items`;
        const response = await fetch(url);
        const data = await response.json();
        
        const container = document.getElementById('itemsContainer');
        
        if (!data.items || data.items.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <div class="empty-state-icon">🌸</div>
                    <p>还没有收集美好事物呢~</p>
                    <p style="margin-top: 10px; color: #999;">点击上方按钮开始收集吧！</p>
                </div>
            `;
            return;
        }
        
        container.innerHTML = data.items.map(item => createItemCard(item)).join('');
    } catch (error) {
        console.error('加载列表失败:', error);
        document.getElementById('itemsContainer').innerHTML = '<div class="loading">加载失败，请刷新重试</div>';
    }
}

// 创建物品卡片
function createItemCard(item) {
    const imageDisplay = item.image_url 
        ? `<img src="${item.image_url}" alt="${item.title}" class="item-image" onerror="this.parentElement.innerHTML='<div class=\'item-image\' style=\'display:flex;align-items:center;justify-content:center;font-size:3em;\'>✨</div>'">`
        : `<div class="item-image" style="display:flex;align-items:center;justify-content:center;font-size:3em;">✨</div>`;
    
    return `
        <div class="item-card">
            ${imageDisplay}
            <div class="item-content">
                <div class="item-title">${escapeHtml(item.title)}</div>
                ${item.description ? `<div class="item-description">${escapeHtml(item.description)}</div>` : ''}
                <div class="item-meta">
                    <span class="item-category">${escapeHtml(item.category || '未分类')}</span>
                    <div class="item-actions">
                        <span class="mood-points">💖 ${item.mood_points || 0}</span>
                        <button class="like-btn" onclick="likeItem(${item.id})" title="点赞">👍</button>
                        <button class="delete-btn" onclick="deleteItem(${item.id})" title="删除">🗑️</button>
                    </div>
                </div>
            </div>
        </div>
    `;
}

// 处理图片选择
function handleImageSelect(event) {
    const file = event.target.files[0];
    if (file) {
        // 显示预览
        const reader = new FileReader();
        reader.onload = function(e) {
            const preview = document.getElementById('imagePreview');
            const previewImg = document.getElementById('previewImg');
            previewImg.src = e.target.result;
            preview.style.display = 'block';
        };
        reader.readAsDataURL(file);
        
        // 清空URL输入
        document.getElementById('itemImageURL').value = '';
    }
}

// 添加美好事物
async function addItem(event) {
    event.preventDefault();
    
    const title = document.getElementById('itemTitle').value;
    const description = document.getElementById('itemDescription').value;
    const category = document.getElementById('itemCategory').value;
    const tags = document.getElementById('itemTags').value;
    const imageFile = document.getElementById('itemImageFile').files[0];
    const imageURL = document.getElementById('itemImageURL').value;
    
    let finalImageURL = imageURL;
    
    // 如果选择了文件，先上传文件
    if (imageFile) {
        try {
            const formData = new FormData();
            formData.append('image', imageFile);
            
            const uploadResponse = await fetch(`${API_BASE}/upload`, {
                method: 'POST',
                body: formData
            });
            
            const uploadData = await uploadResponse.json();
            if (uploadResponse.ok) {
                finalImageURL = uploadData.url;
            } else {
                alert('图片上传失败: ' + (uploadData.error || '未知错误'));
                return;
            }
        } catch (error) {
            console.error('图片上传失败:', error);
            alert('图片上传失败，请重试');
            return;
        }
    }
    
    const item = {
        title: title,
        description: description,
        image_url: finalImageURL,
        category: category,
        tags: tags
    };
    
    try {
        const response = await fetch(`${API_BASE}/items`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(item)
        });
        
        const data = await response.json();
        
        if (response.ok) {
            showReward(`✨ 添加成功！获得 ${data.reward.points} 积分！`);
            closeAddModal();
            document.getElementById('addForm').reset();
            document.getElementById('imagePreview').style.display = 'none';
            loadStats();
            loadItems();
            
            // 检查是否有新解锁的勋章
            if (data.unlocked_badges && data.unlocked_badges.length > 0) {
                setTimeout(() => {
                    showWishRevealModal(data.unlocked_badges, data.revealed_wish);
                }, 500);
            }
        } else {
            alert('添加失败: ' + (data.error || '未知错误'));
        }
    } catch (error) {
        console.error('添加失败:', error);
        alert('添加失败，请重试');
    }
}

// 点赞
async function likeItem(id) {
    try {
        const response = await fetch(`${API_BASE}/items/${id}/like`, {
            method: 'POST'
        });
        
        const data = await response.json();
        
        if (response.ok) {
            showReward(`👍 点赞成功！获得 ${data.reward.points} 积分！`);
            loadStats();
            loadItems();
            
            // 检查是否有新解锁的勋章
            if (data.unlocked_badges && data.unlocked_badges.length > 0) {
                setTimeout(() => {
                    showWishRevealModal(data.unlocked_badges, data.revealed_wish);
                }, 500);
            }
        }
    } catch (error) {
        console.error('点赞失败:', error);
    }
}

// 删除物品
async function deleteItem(id) {
    if (!confirm('确定要删除这个美好事物吗？')) {
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE}/items/${id}`, {
            method: 'DELETE'
        });
        
        if (response.ok) {
            loadStats();
            loadItems();
        }
    } catch (error) {
        console.error('删除失败:', error);
    }
}

// 加载分类
async function loadCategories() {
    try {
        const response = await fetch(`${API_BASE}/categories`);
        const data = await response.json();
        
        const container = document.getElementById('categoryFilters');
        if (data.categories && data.categories.length > 0) {
            container.innerHTML = data.categories.map(cat => 
                `<button class="filter-btn" onclick="filterByCategory('${escapeHtml(cat)}')">${escapeHtml(cat)}</button>`
            ).join('');
        }
    } catch (error) {
        console.error('加载分类失败:', error);
    }
}

// 按分类筛选
function filterByCategory(category) {
    // 更新按钮状态
    document.querySelectorAll('.filter-btn').forEach(btn => {
        btn.classList.remove('active');
        if (btn.textContent.trim() === category || (category === '' && btn.textContent.trim() === '全部')) {
            btn.classList.add('active');
        }
    });
    
    loadItems(category);
}

// 显示添加模态框
function showAddModal() {
    document.getElementById('addModal').style.display = 'block';
}

// 关闭添加模态框
function closeAddModal() {
    document.getElementById('addModal').style.display = 'none';
    // 重置表单和预览
    document.getElementById('addForm').reset();
    document.getElementById('imagePreview').style.display = 'none';
    document.getElementById('previewImg').src = '';
}

// 点击模态框外部关闭
window.onclick = function(event) {
    const modals = ['addModal', 'badgesModal', 'wishesModal', 'wishRevealModal'];
    modals.forEach(modalId => {
        const modal = document.getElementById(modalId);
        if (event.target == modal) {
            if (modalId === 'addModal') closeAddModal();
            else if (modalId === 'badgesModal') closeBadgesModal();
            else if (modalId === 'wishesModal') closeWishesModal();
            else if (modalId === 'wishRevealModal') closeWishRevealModal();
        }
    });
}

// 显示奖励提示
function showReward(message) {
    const toast = document.getElementById('rewardToast');
    toast.textContent = message;
    toast.classList.add('show');
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

// HTML转义
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// 加载勋章
async function loadBadges() {
    try {
        const response = await fetch(`${API_BASE}/badges`);
        const data = await response.json();
        
        if (data.badges) {
            // 可以在这里更新勋章显示，如果需要的话
        }
    } catch (error) {
        console.error('加载勋章失败:', error);
    }
}

// 显示勋章模态框
function showBadgesModal() {
    document.getElementById('badgesModal').style.display = 'block';
    loadBadgesList();
}

// 关闭勋章模态框
function closeBadgesModal() {
    document.getElementById('badgesModal').style.display = 'none';
}

// 加载勋章列表
async function loadBadgesList() {
    try {
        const response = await fetch(`${API_BASE}/badges`);
        const data = await response.json();
        
        const container = document.getElementById('badgesContainer');
        if (!data.badges || data.badges.length === 0) {
            container.innerHTML = '<div class="empty-state">暂无勋章</div>';
            return;
        }
        
        container.innerHTML = data.badges.map(badge => `
            <div class="badge-card ${badge.unlocked ? 'unlocked' : 'locked'}">
                <div class="badge-icon">${badge.icon || '🏆'}</div>
                <div class="badge-info">
                    <div class="badge-name">${escapeHtml(badge.name)}</div>
                    <div class="badge-desc">${escapeHtml(badge.description)}</div>
                    ${badge.unlocked && badge.unlocked_at ? `<div class="badge-time">解锁于 ${new Date(badge.unlocked_at).toLocaleDateString()}</div>` : ''}
                </div>
            </div>
        `).join('');
    } catch (error) {
        console.error('加载勋章失败:', error);
    }
}

// 显示愿望清单模态框
function showWishesModal() {
    document.getElementById('wishesModal').style.display = 'block';
    switchWishTab('pending');
}

// 关闭愿望清单模态框
function closeWishesModal() {
    document.getElementById('wishesModal').style.display = 'none';
}

// 切换愿望标签页
let currentWishTab = 'pending';
function switchWishTab(type, element) {
    currentWishTab = type;
    document.querySelectorAll('.wish-tab').forEach(tab => {
        tab.classList.remove('active');
    });
    if (element) {
        element.classList.add('active');
    }
    loadWishes(type);
}

// 加载愿望列表
async function loadWishes(type = 'pending') {
    try {
        const url = type === 'all' ? `${API_BASE}/wishes` : `${API_BASE}/wishes?type=${type}`;
        const response = await fetch(url);
        const data = await response.json();
        
        const container = document.getElementById('wishesContainer');
        if (!data.wishes || data.wishes.length === 0) {
            container.innerHTML = '<div class="empty-state">暂无愿望</div>';
            return;
        }
        
        container.innerHTML = data.wishes.map(wish => `
            <div class="wish-item">
                <div class="wish-content">${escapeHtml(wish.content)}</div>
                <div class="wish-actions">
                    ${wish.type === 'revealed' ? `<button class="complete-wish-btn" onclick="completeWish(${wish.id})">完成</button>` : ''}
                    <button class="delete-wish-btn" onclick="deleteWish(${wish.id})">删除</button>
                </div>
            </div>
        `).join('');
    } catch (error) {
        console.error('加载愿望失败:', error);
    }
}

// 添加愿望
async function addWish() {
    const input = document.getElementById('newWishInput');
    const content = input.value.trim();
    
    if (!content) {
        alert('请输入愿望内容');
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE}/wishes`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ content: content })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            input.value = '';
            loadWishes(currentWishTab);
        } else {
            alert('添加失败: ' + (data.error || '未知错误'));
        }
    } catch (error) {
        console.error('添加愿望失败:', error);
        alert('添加失败，请重试');
    }
}

// 删除愿望
async function deleteWish(id) {
    if (!confirm('确定要删除这个愿望吗？')) {
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE}/wishes/${id}`, {
            method: 'DELETE'
        });
        
        if (response.ok) {
            loadWishes(currentWishTab);
        }
    } catch (error) {
        console.error('删除愿望失败:', error);
    }
}

// 完成愿望
async function completeWish(id) {
    try {
        const response = await fetch(`${API_BASE}/wishes/${id}/complete`, {
            method: 'POST'
        });
        
        if (response.ok) {
            showReward('🎉 愿望已完成！');
            loadWishes(currentWishTab);
        }
    } catch (error) {
        console.error('完成愿望失败:', error);
    }
}

// 显示愿望弹出模态框
function showWishRevealModal(unlockedBadges, revealedWish) {
    const modal = document.getElementById('wishRevealModal');
    const badgesContainer = document.getElementById('unlockedBadges');
    const wishContainer = document.getElementById('revealedWish');
    
    // 显示解锁的勋章
    if (unlockedBadges && unlockedBadges.length > 0) {
        badgesContainer.innerHTML = unlockedBadges.map(badge => `
            <div class="unlocked-badge-item">
                <div class="unlocked-badge-icon">${badge.icon || '🏆'}</div>
                <div class="unlocked-badge-name">${escapeHtml(badge.name)}</div>
            </div>
        `).join('');
    } else {
        badgesContainer.innerHTML = '';
    }
    
    // 显示弹出的愿望
    if (revealedWish) {
        wishContainer.innerHTML = `
            <div class="revealed-wish-content">
                <div class="revealed-wish-label">🎁 你的愿望：</div>
                <div class="revealed-wish-text">${escapeHtml(revealedWish.content)}</div>
            </div>
        `;
    } else {
        wishContainer.innerHTML = '';
    }
    
    modal.style.display = 'block';
    loadBadges(); // 刷新勋章列表
}

// 关闭愿望弹出模态框
function closeWishRevealModal() {
    document.getElementById('wishRevealModal').style.display = 'none';
}

// 存储打卡数据，用于窗口大小改变时重新渲染
let cachedCheckIns = null;

// 加载打卡热力图
async function loadHeatmap() {
    try {
        const response = await fetch(`${API_BASE}/checkins`);
        const data = await response.json();
        
        if (data.check_ins) {
            cachedCheckIns = data.check_ins;
            renderHeatmap(data.check_ins);
        }
    } catch (error) {
        console.error('加载打卡数据失败:', error);
    }
}

// 窗口大小改变时重新渲染热力图
let resizeTimer;
window.addEventListener('resize', () => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(() => {
        if (cachedCheckIns) {
            renderHeatmap(cachedCheckIns);
        }
    }, 200);
});

// 渲染热力图
function renderHeatmap(checkIns) {
    const container = document.getElementById('heatmapContainer');
    if (!container) return;
    
    // 生成最近一年的日期
    const today = new Date();
    
    // 计算需要显示的天数（最近365天）
    const days = [];
    const counts = Object.values(checkIns);
    const maxCount = counts.length > 0 ? Math.max(...counts, 1) : 1; // 最大打卡次数
    
    for (let i = 364; i >= 0; i--) {
        const date = new Date(today);
        date.setDate(date.getDate() - i);
        const dateStr = date.toISOString().split('T')[0];
        const count = checkIns[dateStr] || 0;
        days.push({ date: dateStr, count: count, dayOfWeek: date.getDay() });
    }
    
    // 按周分组（53周）
    const weeks = [];
    for (let i = 0; i < days.length; i += 7) {
        weeks.push(days.slice(i, i + 7));
    }
    
    // 计算自适应格子大小
    // 先获取父容器宽度，如果获取不到则使用默认值
    const parentContainer = container.parentElement;
    const containerWidth = parentContainer ? parentContainer.offsetWidth : (window.innerWidth - 80);
    const availableWidth = containerWidth - 60; // 减去星期标签和边距
    const daySize = Math.max(8, Math.min(12, Math.floor(availableWidth / 53))); // 8-12px之间自适应
    
    // 生成HTML
    let html = '<div class="heatmap-grid-horizontal">';
    
    // 顶部月份标签行
    html += '<div class="heatmap-months-row">';
    html += '<div class="week-label-space"></div>'; // 星期标签占位
    
    // 计算每个月份的开始和结束周索引（避免重复）
    const monthRanges = [];
    const seenMonths = new Set(); // 用于跟踪已处理的月份，避免重复
    
    let currentMonth = null;
    let monthStartIndex = 0;
    
    weeks.forEach((week, weekIndex) => {
        if (week.length > 0) {
            const firstDate = new Date(week[0].date);
            const year = firstDate.getFullYear();
            const month = firstDate.getMonth();
            const monthKey = `${year}-${month}`;
            
            // 如果是新月份且之前没处理过
            if (currentMonth !== monthKey && !seenMonths.has(monthKey)) {
                // 如果之前有月份，先保存它
                if (currentMonth !== null) {
                    const prevMonth = parseInt(currentMonth.split('-')[1]);
                    monthRanges.push({
                        month: prevMonth,
                        startIndex: monthStartIndex,
                        endIndex: weekIndex
                    });
                }
                
                currentMonth = monthKey;
                monthStartIndex = weekIndex;
                seenMonths.add(monthKey);
            }
        }
    });
    
    // 保存最后一个月份
    if (currentMonth !== null) {
        const lastMonth = parseInt(currentMonth.split('-')[1]);
        monthRanges.push({
            month: lastMonth,
            startIndex: monthStartIndex,
            endIndex: weeks.length
        });
    }
    
    // 渲染月份标签
    monthRanges.forEach(range => {
        const monthWidth = (range.endIndex - range.startIndex) * (daySize + 2);
        html += `<div class="month-label-top" style="width: ${monthWidth}px">${range.month + 1}月</div>`;
    });
    
    html += '</div>';
    
    // 星期标签和日期格子
    const weekDays = ['日', '一', '二', '三', '四', '五', '六'];
    for (let dayOfWeek = 0; dayOfWeek < 7; dayOfWeek++) {
        html += '<div class="heatmap-week-row">';
        html += `<div class="week-label-vertical">${weekDays[dayOfWeek]}</div>`;
        
        weeks.forEach(week => {
            const day = week.find(d => d.dayOfWeek === dayOfWeek);
            if (day) {
                const intensity = day.count > 0 ? Math.min(day.count / maxCount, 1) : 0;
                const level = Math.floor(intensity * 4); // 0-4级
                const levelClass = `level-${level}`;
                const title = `${day.date}\n打卡${day.count}次`;
                
                html += `<div class="heatmap-day ${levelClass}" style="width: ${daySize}px; height: ${daySize}px;" title="${title}"></div>`;
            } else {
                html += `<div class="heatmap-day empty" style="width: ${daySize}px; height: ${daySize}px;"></div>`;
            }
        });
        
        html += '</div>';
    }
    
    html += '</div>';
    
    // 图例
    html += '<div class="heatmap-legend">';
    html += '<span>较少</span>';
    for (let i = 0; i <= 4; i++) {
        html += `<div class="heatmap-day level-${i}" style="width: ${daySize}px; height: ${daySize}px;"></div>`;
    }
    html += '<span>较多</span>';
    html += '</div>';
    
    container.innerHTML = html;
}


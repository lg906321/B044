const API_BASE = 'http://localhost:8080/api/sign';

new Vue({
    el: '#app',
    data: {
        userId: 1,
        currentYear: 0,
        currentMonth: 0,
        today: 0,
        todaySigned: false,
        signDays: [],
        weekdays: ['日', '一', '二', '三', '四', '五', '六'],
        message: '',
        messageType: ''
    },
    computed: {
        daysInMonth() {
            const date = new Date(this.currentYear, this.currentMonth, 0);
            return date.getDate();
        },
        emptyDays() {
            const date = new Date(this.currentYear, this.currentMonth - 1, 1);
            return date.getDay();
        }
    },
    mounted() {
        this.initDate();
        this.loadStatus();
    },
    methods: {
        initDate() {
            const now = new Date();
            this.currentYear = now.getFullYear();
            this.currentMonth = now.getMonth() + 1;
            this.today = now.getDate();
        },
        async loadStatus() {
            try {
                const response = await fetch(`${API_BASE}/status?user_id=${this.userId}`);
                const data = await response.json();
                
                if (data.success && data.data) {
                    this.currentYear = data.data.year;
                    this.currentMonth = data.data.month;
                    this.todaySigned = data.data.todaySigned;
                    this.signDays = data.data.signDays;
                } else {
                    this.showMessage('加载状态失败: ' + data.message, 'error');
                }
            } catch (error) {
                console.error(error);
                this.showMessage('网络错误，请确认后端服务已启动', 'error');
            }
        },
        async doCheckIn() {
            if (this.todaySigned) {
                return;
            }
            
            try {
                const response = await fetch(`${API_BASE}/checkin?user_id=${this.userId}`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    }
                });
                const data = await response.json();
                
                if (data.success) {
                    this.showMessage('签到成功！', 'success');
                    this.loadStatus();
                } else {
                    this.showMessage(data.message, 'error');
                }
            } catch (error) {
                console.error(error);
                this.showMessage('网络错误，请确认后端服务已启动', 'error');
            }
        },
        isSigned(day) {
            return this.signDays.includes(day);
        },
        getDayClass(day) {
            const classes = [];
            if (day === this.today) {
                classes.push('today');
            }
            if (this.isSigned(day)) {
                classes.push('signed');
            }
            return classes;
        },
        showMessage(msg, type) {
            this.message = msg;
            this.messageType = type;
            setTimeout(() => {
                this.message = '';
            }, 3000);
        }
    }
});

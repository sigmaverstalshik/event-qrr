from django.contrib import admin
from django.utils.html import format_html
import qrcode
import base64
from io import BytesIO
from .models import Ticket


@admin.register(Ticket)
class TicketAdmin(admin.ModelAdmin):
    list_display    = ['holder_email', 'holder_name', 'event', 'ticket_type', 'status_badge', 'issued_at']
    list_filter     = ['status', 'ticket_type', 'event']
    search_fields   = ['holder_email', 'holder_name']
    readonly_fields = ['id', 'qr_token', 'qr_image', 'issued_at', 'scanned_at']

    fieldsets = [
        ('Держатель', {'fields': ['holder_name', 'holder_email']}),
        ('Билет',     {'fields': ['event', 'ticket_type', 'status']}),
        ('QR код',    {'fields': ['qr_image', 'qr_token']}),
        ('Даты',      {'fields': ['issued_at', 'scanned_at', 'cancelled_at']}),
    ]

    def status_badge(self, obj):
        colors = {
            'issued':    ('blue',  'Выдан'),
            'scanned':   ('green', 'Отсканирован'),
            'cancelled': ('red',   'Аннулирован'),
        }
        color, label = colors.get(obj.status, ('gray', obj.status))
        return format_html('<span style="background:{};color:white;padding:2px 8px;border-radius:4px">{}</span>', color, label)
    status_badge.short_description = 'Статус'

    def qr_image(self, obj):
        if not obj.qr_token:
            return '—'
        qr = qrcode.make(obj.qr_token)
        buffer = BytesIO()
        qr.save(buffer, format='PNG')
        img_b64 = base64.b64encode(buffer.getvalue()).decode()
        return format_html('<img src="data:image/png;base64,{}" style="width:200px;height:200px"/>', img_b64)
    qr_image.short_description = 'QR код'

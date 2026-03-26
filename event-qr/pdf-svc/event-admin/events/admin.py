from django.contrib import admin
from django.utils.html import format_html
from django.db import connection
from .models import Event


@admin.register(Event)
class EventAdmin(admin.ModelAdmin):
    list_display    = ['title', 'venue', 'starts_at', 'status']
    list_filter     = ['status']
    search_fields   = ['title', 'venue']
    readonly_fields = ['id', 'created_at', 'updated_at']
    exclude         = ['created_by']

    fieldsets = [
        ('Основное',      {'fields': ['id', 'title', 'description', 'status']}),
        ('Место и время', {'fields': ['venue', 'starts_at', 'ends_at', 'capacity']}),
        ('Служебное',     {'fields': ['created_at', 'updated_at']}),
    ]

    def save_model(self, request, obj, form, change):
        if not change:
            with connection.cursor() as cursor:
                cursor.execute("SELECT id FROM users WHERE email = %s LIMIT 1", [request.user.email])
                row = cursor.fetchone()
                if row:
                    obj.__dict__['created_by'] = row[0]
        super().save_model(request, obj, form, change)

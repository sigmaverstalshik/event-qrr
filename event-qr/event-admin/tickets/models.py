from django.db import models
import uuid
import hmac
import hashlib
import time
import os


class Ticket(models.Model):
    STATUS_CHOICES = [
        ('issued', 'Выдан'),
        ('scanned', 'Отсканирован'),
        ('cancelled', 'Аннулирован'),
    ]
    TYPE_CHOICES = [
        ('general', 'Обычный'),
        ('vip', 'VIP'),
        ('staff', 'Персонал'),
    ]

    id           = models.UUIDField(primary_key=True, default=uuid.uuid4, editable=False)
    event        = models.ForeignKey('events.Event', on_delete=models.PROTECT, verbose_name='Мероприятие')
    holder_name  = models.CharField('Имя', max_length=255, blank=True)
    holder_email = models.EmailField('Email')
    ticket_type  = models.CharField('Тип', max_length=50, choices=TYPE_CHOICES, default='general')
    status       = models.CharField('Статус', max_length=20, choices=STATUS_CHOICES, default='issued')
    qr_token     = models.CharField(max_length=512, unique=True, editable=False)
    pdf_path     = models.CharField(max_length=512, blank=True)
    issued_at    = models.DateTimeField(auto_now_add=True)
    scanned_at   = models.DateTimeField(null=True, blank=True)
    cancelled_at = models.DateTimeField(null=True, blank=True)

    class Meta:
        db_table = 'tickets'
        verbose_name = 'Билет'
        verbose_name_plural = 'Билеты'
        ordering = ['-issued_at']
        managed = False

    def __str__(self):
        return f'{self.holder_email} — {self.event}'

    def save(self, *args, **kwargs):
        if not self.qr_token:
            secret    = os.environ.get('QR_SECRET', 'qrsecret123').encode()
            ticket_id = str(self.id)
            event_id  = str(self.event_id)
            issued_at = str(int(time.time()))
            payload   = f"{ticket_id}.{event_id}.{issued_at}"
            signature = hmac.new(secret, payload.encode(), hashlib.sha256).hexdigest()
            self.qr_token = f"{payload}.{signature}"
        super().save(*args, **kwargs)

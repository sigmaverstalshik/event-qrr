from django.db import models
import uuid


class Event(models.Model):
    STATUS_CHOICES = [
        ('draft', 'Черновик'),
        ('published', 'Опубликовано'),
        ('cancelled', 'Отменено'),
        ('finished', 'Завершено'),
    ]

    id          = models.UUIDField(primary_key=True, default=uuid.uuid4, editable=False)
    title       = models.CharField('Название', max_length=255)
    description = models.TextField('Описание', blank=True)
    venue       = models.CharField('Место проведения', max_length=255, blank=True)
    starts_at   = models.DateTimeField('Начало')
    ends_at     = models.DateTimeField('Конец', null=True, blank=True)
    capacity    = models.IntegerField('Вместимость', null=True, blank=True)
    status      = models.CharField('Статус', max_length=20, choices=STATUS_CHOICES, default='draft')
    created_by  = models.UUIDField('Создал', null=True, blank=True)
    created_at  = models.DateTimeField(auto_now_add=True)
    updated_at  = models.DateTimeField(auto_now=True)

    class Meta:
        db_table = 'events'
        verbose_name = 'Мероприятие'
        verbose_name_plural = 'Мероприятия'
        ordering = ['-starts_at']
        managed = False

    def __str__(self):
        return self.title

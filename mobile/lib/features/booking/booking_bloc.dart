import 'dart:async';

import 'package:client/client.dart';
import 'package:shared/shared.dart';

import '../../core/bloc/bloc.dart';
import '../dashboard/widgets/dashboard_views.dart' show errorMessage;

/// Una persona de la reserva, mientras se arma.
final class ItemDraft {
  const ItemDraft({required this.key, this.person = '', this.detail, this.extraIds = const {}, this.employeeId});

  /// Identifica la tarjeta aunque cambie de lugar.
  final int key;
  final String person;

  /// El servicio elegido, con sus extras; `null` = sin elegir.
  final ServiceDetail? detail;
  final Set<String> extraIds;

  /// `null` = cualquiera disponible.
  final String? employeeId;

  int get price =>
      (detail?.card.finalPrice ?? 0) +
      (detail?.extras ?? const <ExtraOption>[])
          .where((e) => extraIds.contains(e.extraId))
          .fold(0, (sum, e) => sum + e.price);

  BookingItem get item => BookingItem(
    personName: person,
    serviceId: detail?.card.id ?? '',
    extraIds: extraIds.toList(),
    employeeId: employeeId,
  );

  ItemDraft copyWith({String? person, ServiceDetail? detail, Set<String>? extraIds, String? Function()? employeeId}) =>
      ItemDraft(
        key: key,
        person: person ?? this.person,
        detail: detail ?? this.detail,
        extraIds: extraIds ?? this.extraIds,
        employeeId: employeeId == null ? this.employeeId : employeeId(),
      );
}

sealed class BookingEvent {
  const BookingEvent();
}

final class BookingStarted extends BookingEvent {
  const BookingStarted();
}

final class BookingItemAdded extends BookingEvent {
  const BookingItemAdded();
}

final class BookingItemRemoved extends BookingEvent {
  const BookingItemRemoved(this.key);

  final int key;
}

final class BookingPersonChanged extends BookingEvent {
  const BookingPersonChanged(this.key, this.person);

  final int key;
  final String person;
}

final class BookingServiceChosen extends BookingEvent {
  const BookingServiceChosen(this.key, this.serviceId);

  final int key;
  final String serviceId;
}

final class BookingExtraToggled extends BookingEvent {
  const BookingExtraToggled(this.key, this.extraId);

  final int key;
  final String extraId;
}

final class BookingEmployeeChosen extends BookingEvent {
  const BookingEmployeeChosen(this.key, this.employeeId);

  final int key;
  final String? employeeId;
}

final class BookingDayChosen extends BookingEvent {
  const BookingDayChosen(this.day);

  /// El día (fecha de pared del local, sin hora).
  final DateTime day;
}

final class BookingSlotChosen extends BookingEvent {
  const BookingSlotChosen(this.slot);

  final Slot slot;
}

/// Pide de nuevo los horarios (tras cambiar los nombres o un 409).
final class BookingSearched extends BookingEvent {
  const BookingSearched();
}

/// Solo del personal: el cliente registrado, o null para uno sin cuenta.
final class BookingCustomerChosen extends BookingEvent {
  const BookingCustomerChosen(this.customer);

  final Customer? customer;
}

final class BookingSubmitted extends BookingEvent {
  const BookingSubmitted({this.notes = '', this.guestName = '', this.guestPhone = '', this.paymentMethod});

  final String notes;

  /// Cómo piensa pagar el cliente; `null` = lo decide después.
  final PaymentMethod? paymentMethod;

  /// Solo del personal, para un cliente sin cuenta.
  final String guestName;
  final String guestPhone;
}

final class BookingState {
  const BookingState({
    this.loading = true,
    this.services = const [],
    this.manicurists = const [],
    this.items = const [],
    this.day,
    this.availability,
    this.searching = false,
    this.slot,
    this.customer,
    this.submitting = false,
    this.error,
    this.fields = const {},
    this.booked,
  });

  final bool loading;
  final List<CatalogCard> services;
  final List<Manicurist> manicurists;
  final List<ItemDraft> items;
  final DateTime? day;
  final AvailabilityDay? availability;
  final bool searching;
  final Slot? slot;
  final Customer? customer;
  final bool submitting;
  final String? error;

  /// Errores por campo del backend (`items.0.service_id`, `customer_phone`).
  final Map<String, String> fields;

  /// La cita ya reservada: la pantalla se cierra.
  final Appointment? booked;

  int get total => items.fold(0, (sum, i) => sum + i.price);

  bool get ready => day != null && items.isNotEmpty && items.every((i) => i.detail != null);

  /// Las manicuristas que hacen lo de [item].
  List<Manicurist> ableFor(ItemDraft item) => [
    for (final m in manicurists)
      if (item.detail != null && m.canDo(item.detail!.card.id, item.extraIds)) m,
  ];

  BookingState copyWith({
    bool? loading,
    List<CatalogCard>? services,
    List<Manicurist>? manicurists,
    List<ItemDraft>? items,
    DateTime? day,
    AvailabilityDay? Function()? availability,
    bool? searching,
    Slot? Function()? slot,
    Customer? Function()? customer,
    bool? submitting,
    String? Function()? error,
    Map<String, String>? fields,
    Appointment? booked,
  }) => BookingState(
    loading: loading ?? this.loading,
    services: services ?? this.services,
    manicurists: manicurists ?? this.manicurists,
    items: items ?? this.items,
    day: day ?? this.day,
    availability: availability == null ? this.availability : availability(),
    searching: searching ?? this.searching,
    slot: slot == null ? this.slot : slot(),
    customer: customer == null ? this.customer : customer(),
    submitting: submitting ?? this.submitting,
    error: error == null ? this.error : error(),
    fields: fields ?? this.fields,
    booked: booked ?? this.booked,
  );
}

/// Reservar: el cliente para sí (y otras personas), o el personal para un
/// cliente ([staff] no es null). Cada cambio que mueve la duración, quién
/// lo hace o el día vuelve a pedir los horarios.
class BookingBloc extends Bloc<BookingEvent, BookingState> {
  BookingBloc(this._catalog, this._booking, {this.staff, String? serviceId, String person = ''})
    : _initialService = serviceId,
      _initialPerson = person,
      super(const BookingState()) {
    add(const BookingStarted());
  }

  final CatalogApi _catalog;
  final BookingApi _booking;

  /// La API del dashboard cuando agenda el personal.
  final AgendaAdminApi? staff;

  String? _initialService;
  final String _initialPerson;
  var _nextKey = 0;
  final _details = <String, ServiceDetail>{};
  Timer? _debounce;

  @override
  Stream<BookingState> mapEventToState(BookingEvent event) async* {
    switch (event) {
      case BookingStarted():
        try {
          final (services, manicurists) = await (_catalog.services(), _booking.manicurists()).wait;
          var item = ItemDraft(key: _nextKey++, person: _initialPerson);
          if (_initialService case final id? when services.any((s) => s.id == id)) {
            item = item.copyWith(detail: await _detail(id));
          }
          yield state.copyWith(loading: false, services: services, manicurists: manicurists, items: [item]);
        } on ParallelWaitError<(List<CatalogCard>?, List<Manicurist>?), (AsyncError?, AsyncError?)> catch (e) {
          yield state.copyWith(loading: false, error: () => errorMessage((e.errors.$1 ?? e.errors.$2)!.error));
        } on Object catch (e) {
          yield state.copyWith(loading: false, error: () => errorMessage(e));
        }
        _initialService = null;
      case BookingItemAdded():
        yield* _search(
          state.copyWith(
            items: [
              ...state.items,
              ItemDraft(key: _nextKey++),
            ],
          ),
        );
      case BookingItemRemoved(:final key):
        if (state.items.length == 1) return;
        yield* _search(state.copyWith(items: [...state.items.where((i) => i.key != key)]));
      case BookingPersonChanged(:final key, :final person):
        yield state.copyWith(items: _update(key, (i) => i.copyWith(person: person)));
        // Los nombres deciden quién va seguido: se busca al dejar de escribir.
        _debounce?.cancel();
        _debounce = Timer(const Duration(milliseconds: 600), () => add(const BookingSearched()));
      case BookingServiceChosen(:final key, :final serviceId):
        try {
          final detail = await _detail(serviceId);
          yield* _search(
            state.copyWith(
              items: _update(key, (i) => ItemDraft(key: i.key, person: i.person, detail: detail)),
            ),
          );
        } on Object catch (e) {
          yield state.copyWith(error: () => errorMessage(e));
        }
      case BookingExtraToggled(:final key, :final extraId):
        final items = _update(key, (i) {
          final extras = {...i.extraIds};
          if (!extras.remove(extraId)) extras.add(extraId);
          return i.copyWith(extraIds: extras);
        });
        yield* _search(state.copyWith(items: _dropUnable(items)));
      case BookingEmployeeChosen(:final key, :final employeeId):
        yield* _search(state.copyWith(items: _update(key, (i) => i.copyWith(employeeId: () => employeeId))));
      case BookingDayChosen(:final day):
        yield* _search(state.copyWith(day: day));
      case BookingSearched():
        yield* _search(state);
      case BookingSlotChosen(:final slot):
        yield state.copyWith(slot: () => slot, error: () => null);
      case BookingCustomerChosen(:final customer):
        yield state.copyWith(customer: () => customer, fields: const {});
      case BookingSubmitted():
        yield* _submit(event);
    }
  }

  Future<ServiceDetail> _detail(String id) async => _details[id] ??= await _catalog.service(id);

  List<ItemDraft> _update(int key, ItemDraft Function(ItemDraft) change) => [
    for (final i in state.items) i.key == key ? change(i) : i,
  ];

  /// Quita la manicurista elegida si ya no hace lo que se marcó.
  List<ItemDraft> _dropUnable(List<ItemDraft> items) => [
    for (final i in items)
      if (i.employeeId != null && !state.copyWith(items: items).ableFor(i).any((m) => m.id == i.employeeId))
        i.copyWith(employeeId: () => null)
      else
        i,
  ];

  Stream<BookingState> _search(BookingState next) async* {
    _debounce?.cancel();
    final cleared = next.copyWith(slot: () => null, availability: () => null, fields: const {}, error: () => null);
    if (!cleared.ready) {
      yield cleared.copyWith(searching: false);
      return;
    }
    yield cleared.copyWith(searching: true);
    final items = [for (final i in cleared.items) i.item];
    try {
      final day = await (staff?.availability(cleared.day!, items) ?? _booking.availability(cleared.day!, items));
      yield state.copyWith(searching: false, availability: () => day);
    } on ApiException catch (e) {
      yield state.copyWith(searching: false, fields: e.fields, error: () => ApiErrors.of(e));
    } on Object catch (e) {
      yield state.copyWith(searching: false, error: () => errorMessage(e));
    }
  }

  Stream<BookingState> _submit(BookingSubmitted event) async* {
    final slot = state.slot;
    if (slot == null) {
      yield state.copyWith(error: () => 'Elige uno de los horarios disponibles.');
      return;
    }
    yield state.copyWith(submitting: true, error: () => null, fields: const {});
    final items = [for (final i in state.items) i.item];
    try {
      final staff = this.staff;
      final booked = staff == null
          ? await _booking.book(slot.startsAt, items, notes: event.notes, paymentMethod: event.paymentMethod)
          : await staff.book(
              slot.startsAt,
              items,
              customer: state.customer,
              name: event.guestName,
              phone: event.guestPhone,
              notes: event.notes,
            );
      yield state.copyWith(submitting: false, booked: booked);
    } on ApiException catch (e) {
      yield state.copyWith(submitting: false, fields: e.fields, error: () => ApiErrors.of(e));
      if (e.status == 409) add(const BookingSearched());
    } on Object catch (e) {
      yield state.copyWith(submitting: false, error: () => errorMessage(e));
    }
  }

  @override
  Future<void> dispose() {
    _debounce?.cancel();
    return super.dispose();
  }
}
